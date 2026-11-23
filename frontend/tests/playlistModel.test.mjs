import test from 'node:test';
import assert from 'node:assert/strict';
import { comparePlaylistSource, reorderItemIds, toQueueVideos } from '../src/features/playlists/playlistModel.ts';

const local = {
  id: 1, name: 'Saved', sourceId: 'PL1234567890123', sourceUrl: '', createdAt: '', updatedAt: '',
  items: [
    { id: 2, videoId: 'dQw4w9WgXcQ', title: 'First', position: 0 },
    { id: 3, videoId: 'M7lc1UVf-VE', title: 'Local edit', position: 1 },
  ],
};

test('source comparison only proposes additions; local edits remain intact', () => {
  const remote = { sourceId: local.sourceId, videos: [{ id: 'dQw4w9WgXcQ', title: 'New remote title' }, { id: 'XXXXXXXXXXX', title: 'New' }] };
  const result = comparePlaylistSource(local, remote);
  assert.deepEqual(result.additions.map(item => item.id), ['XXXXXXXXXXX']);
  assert.deepEqual(result.missingFromSource.map(item => item.videoId), ['M7lc1UVf-VE']);
  assert.equal(local.items[0].title, 'First');
});

test('different source cannot be compared', () => {
  assert.throws(() => comparePlaylistSource(local, {sourceId:'PL0000000000000', videos:[]}));
});

test('move by stable item id preserves list when target is absent', () => {
  assert.deepEqual(reorderItemIds(local.items, 3, 2), [3, 2]);
  assert.deepEqual(reorderItemIds(local.items, 2, 99), [2, 3]);
});

test('playlist playback queue respects user order', () => {
  assert.deepEqual(toQueueVideos(local).map(item => item.id), ['dQw4w9WgXcQ', 'M7lc1UVf-VE']);
});
