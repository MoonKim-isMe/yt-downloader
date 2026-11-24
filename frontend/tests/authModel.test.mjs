import assert from 'node:assert/strict';
import test from 'node:test';
import {buildRequests} from '../src/features/downloads/downloadModel.ts';

test('download requests preserve the selected profile identifier without cookie values', () => {
  const items = [{id:'dQw4w9WgXcQ',title:'영상'}];
  const reqs = buildRequests(items,{mode:'video',format:'mp4',fragments:2,rateLimitKiB:0,profileId:'a'.repeat(32)});
  assert.equal(reqs[0].profileId,'a'.repeat(32));
  assert.equal('cookiesFile' in reqs[0],false);
  assert.equal('browser' in reqs[0],false);
});
test('downloads without a profile remain anonymous', () => {
  const reqs = buildRequests([{id:'dQw4w9WgXcQ',title:'영상'}],
    {mode:'mp3',format:'mp4',fragments:1,rateLimitKiB:0,profileId:''});
  assert.equal('profileId' in reqs[0],false);
});
