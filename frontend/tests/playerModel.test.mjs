import test from 'node:test';
import assert from 'node:assert/strict';
import {
  parseYouTubeVideoUrl, appendToQueue, removeFromQueue, nextQueueIndex,
  makeShufflePool, defaultPlaybackState, formatSeconds, reorderQueue, moveQueueIndex, playlistQueueChanged, linkPlaybackToPlaylist, activeVideo, playDirectVideo, addDirectVideoToQueue, resumeQueueIndex, clearPlaybackQueue, MAX_QUEUE_SIZE,
} from '../src/features/player/playerModel.ts';

const id = 'dQw4w9WgXcQ';
test('YouTube URL formats', () => {
  for (const url of [
    `https://www.youtube.com/watch?v=${id}&list=PLdummy`,
    `https://youtu.be/${id}?t=12`,
    `https://youtube.com/shorts/${id}`,
    `https://m.youtube.com/live/${id}`,
    `https://music.youtube.com/watch?v=${id}`,
    `https://www.youtube-nocookie.com/embed/${id}`,
  ]) assert.equal(parseYouTubeVideoUrl(url).id, id);
});
test('rejects spoofed, playlist-only and invalid URLs', () => {
  for (const url of [
    `https://youtube.com.evil.example/watch?v=${id}`,
    `file:///watch?v=${id}`,
    `https://www.youtube.com/playlist?list=PLabc`,
    `https://www.youtube.com/watch?v=bad`,
    `https://example.com/watch?v=${id}`,
  ]) assert.throws(() => parseYouTubeVideoUrl(url));
});
test('queue insertion/removal keeps selected item', () => {
  const s1 = appendToQueue(defaultPlaybackState, { id, title: '첫 번째' });
  const s2 = appendToQueue(s1, { id: 'M7lc1UVf-VE', title: '두 번째' });
  assert.equal(s2.currentIndex, 1);
  assert.equal(removeFromQueue(s2, 0).currentIndex, 0);
  assert.equal(removeFromQueue(s1, 0).currentIndex, -1);
});
test('repeat and shuffle index behavior', () => {
  const queue = [{ id, title: id }, { id: 'M7lc1UVf-VE', title: 'two' }, { id: 'AAAAAAAAAAA', title: 'three' }];
  const state = { ...defaultPlaybackState, queue, currentIndex: 2 };
  assert.equal(nextQueueIndex(state, [], true).index, -1);
  assert.equal(nextQueueIndex({ ...state, repeatMode: 'all' }, [], true).index, 0);
  assert.equal(nextQueueIndex({ ...state, repeatMode: 'one' }, [], true).index, 2);
  const shuffled = { ...state, repeatMode: 'all', shuffle: true };
  const pool = makeShufflePool(3, 2);
  const first = nextQueueIndex(shuffled, pool, true, () => 0);
  const second = nextQueueIndex({ ...shuffled, currentIndex: first.index }, first.pool, true, () => 0);
  assert.notEqual(first.index, second.index);
  assert.notEqual(second.index, 2);
});
test('duration formatting', () => {
  assert.equal(formatSeconds(65), '01:05');
  assert.equal(formatSeconds(3661), '1:01:01');
});
test('no automatic shuffle repeat when repeat is off', () => {
  const s = { ...defaultPlaybackState, queue: [{ id, title: id }, { id: 'M7lc1UVf-VE', title: '2' }], currentIndex: 0, shuffle: true };
  const first = nextQueueIndex(s, makeShufflePool(2, 0), true);
  assert.equal(first.index, 1);
  const second = nextQueueIndex({ ...s, currentIndex: 1 }, first.pool, true);
  assert.equal(second.index, -1);
});

test('queue reorder preserves active occurrence, position and playback settings', () => {
  const queue = [{ id, title: 'first' }, { id: 'M7lc1UVf-VE', title: 'second' }, { id, title: 'duplicate' }];
  const state = { ...defaultPlaybackState, queue, currentIndex: 2, positionSeconds: 42, repeatMode: 'all', shuffle: true, volume: 35 };
  const moved = reorderQueue(state, 2, 0);
  assert.deepEqual(moved.queue, [queue[2], queue[0], queue[1]]);
  assert.equal(moved.currentIndex, 0);
  assert.equal(moved.queue[moved.currentIndex], queue[2]);
  assert.equal(moved.positionSeconds, 42);
  assert.equal(moved.repeatMode, 'all');
  assert.equal(moved.shuffle, true);
  assert.equal(moved.volume, 35);
  assert.deepEqual(state.queue, queue);
  const crossed = reorderQueue(state, 0, 2);
  assert.equal(crossed.currentIndex, 1);
  assert.equal(crossed.queue[crossed.currentIndex], queue[2]);
  assert.equal(nextQueueIndex({ ...crossed, shuffle: false }, [], true).index, 2);
  assert.equal(reorderQueue(state, -1, 0), state);
  assert.equal(reorderQueue(state, 0, 3), state);
  assert.equal(reorderQueue(state, 1, 1), state);
});

test('queue reorder remaps shuffle pool and history by position', () => {
  assert.deepEqual([0, 1, 2, 3].map(i => moveQueueIndex(i, 0, 3)), [3, 0, 1, 2]);
  assert.deepEqual([0, 1, 2, 3].map(i => moveQueueIndex(i, 3, 0)), [1, 2, 3, 0]);
  assert.equal(moveQueueIndex(-1, 3, 0), -1);
});

test('linked queue detects additions, removals and ordering but ignores playback settings', () => {
  const a = { id, title: 'first' };
  const b = { id: 'M7lc1UVf-VE', title: 'second' };
  const baseline = [a,b];
  assert.equal(playlistQueueChanged([a,b], baseline), false);
  assert.equal(playlistQueueChanged([b,a], baseline), true);
  assert.equal(playlistQueueChanged([a], baseline), true);
  assert.equal(playlistQueueChanged([a,b,a], baseline), false);
  assert.equal(playlistQueueChanged([{...a,title:'new'},b], baseline), true);
  assert.equal(playlistQueueChanged([], baseline), true);
  const state = linkPlaybackToPlaylist({...defaultPlaybackState,queue:baseline,currentIndex:1,positionSeconds:25}, 11);
  const fork = linkPlaybackToPlaylist(state, 22);
  assert.equal(state.sourcePlaylistId, 11);
  assert.equal(fork.sourcePlaylistId, 22);
  assert.deepEqual(fork.queue, state.queue);
  assert.equal(fork.currentIndex, 1);
  assert.equal(fork.positionSeconds, 25);
  assert.equal(reorderQueue(fork,1,0).sourcePlaylistId, 22);
  assert.equal(removeFromQueue(fork,1).sourcePlaylistId, 22);
});

test('direct URL playback does not modify the linked queue and adding preserves position', () => {
  const a = {id, title:'A'};
  const b = {id:'M7lc1UVf-VE', title:'B'};
  const c = {id:'AAAAAAAAAAA', title:'C'};
  const initial = {...defaultPlaybackState, sourcePlaylistId:42, queue:[a,b], currentIndex:1, positionSeconds:15};
  const direct = playDirectVideo(initial,c);
  assert.equal(activeVideo(direct),c);
  assert.equal(direct.queue,initial.queue);
  assert.equal(direct.currentIndex,1);
  assert.equal(direct.sourcePlaylistId,42);
  assert.equal(direct.positionSeconds,0);
  assert.equal(resumeQueueIndex(direct),1);
  const watching = {...direct,positionSeconds:29};
  const added = addDirectVideoToQueue(watching);
  assert.deepEqual(added.queue,[a,b,c]);
  assert.equal(added.currentIndex,2);
  assert.equal(added.directVideo,undefined);
  assert.equal(activeVideo(added),c);
  assert.equal(added.positionSeconds,29);
  assert.equal(added.sourcePlaylistId,42);
  assert.equal(addDirectVideoToQueue(added),added);
  const existing = playDirectVideo(direct,a);
  assert.equal(existing.queue,initial.queue);
  assert.equal(existing.currentIndex,0);
  assert.equal(existing.directVideo,undefined);
  assert.equal(activeVideo(existing),a);
  const reordered = reorderQueue(watching,1,0);
  assert.equal(reordered.currentIndex,0);
  assert.equal(activeVideo(reordered),c);
  const removed = removeFromQueue(watching,1);
  assert.equal(activeVideo(removed),c);
  assert.equal(removed.positionSeconds,29);
  const cleared = clearPlaybackQueue(watching);
  assert.deepEqual(cleared.queue,[]);
  assert.equal(cleared.currentIndex,-1);
  assert.equal(activeVideo(cleared),c);
  assert.equal(cleared.positionSeconds,29);
  assert.equal(resumeQueueIndex(cleared),-1);
  assert.equal(appendToQueue(watching,b).directVideo,undefined);
});

test('direct playback works with empty or full queues without duplicate insertion', () => {
  const a = {id,title:'A'};
  const b = {id:'M7lc1UVf-VE',title:'B'};
  const empty = playDirectVideo(defaultPlaybackState,a);
  assert.equal(empty.currentIndex,-1);
  assert.equal(activeVideo(empty),a);
  assert.equal(addDirectVideoToQueue(empty).currentIndex,0);
  const full = {...defaultPlaybackState,queue:Array(MAX_QUEUE_SIZE).fill(a),currentIndex:0};
  const direct = playDirectVideo(full,b);
  assert.equal(activeVideo(direct),b);
  assert.throws(()=>addDirectVideoToQueue(direct));
  assert.equal(direct.queue.length,MAX_QUEUE_SIZE);
  const duplicate = {...direct,directVideo:a,positionSeconds:12};
  const existing = addDirectVideoToQueue(duplicate);
  assert.equal(existing.queue,full.queue);
  assert.equal(existing.positionSeconds,12);
  assert.equal(existing.currentIndex,0);
});
