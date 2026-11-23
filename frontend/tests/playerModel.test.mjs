import test from 'node:test';
import assert from 'node:assert/strict';
import {
  parseYouTubeVideoUrl, appendToQueue, removeFromQueue, nextQueueIndex,
  makeShufflePool, defaultPlaybackState, formatSeconds,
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
