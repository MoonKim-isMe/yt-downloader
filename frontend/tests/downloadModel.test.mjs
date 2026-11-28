import test from 'node:test';
import assert from 'node:assert/strict';
import { appendUnique, buildQueueDownloadRequests, buildRequests, formatBytes, parseSegment, parseTimestamp, withPlaylistName } from '../src/features/downloads/downloadModel.ts';
const first = {id:'dQw4w9WgXcQ',title:'Sample'};
const second = {id:'M7lc1UVf-VE',title:'Video 2'};

test('download selection deduplicates video IDs', () => {
  assert.deepEqual(appendUnique([first],[first,second]),[first,second]);
  assert.throws(()=>appendUnique([],[{id:'../../etc',title:'X'}]));
});
test('accepts timestamps in MM:SS and HH:MM:SS', () => {
  assert.equal(parseTimestamp('01:20'),80);
  assert.equal(parseTimestamp('1:02:03'),3723);
  assert.deepEqual(parseSegment('00:30','01:30'),{startSeconds:30,endSeconds:90});
});
test('rejects invalid time selections', () => {
  for(const entry of ['abc','00:69','12','1:5:78']) assert.throws(()=>parseTimestamp(entry));
  assert.throws(()=>parseSegment('02:00','01:00'));
});
test('builds batch requests and disallows batch segment extraction', () => {
  const options = {mode:'mp3',format:'mp4',fragments:2,rateLimitKiB:512};
  const requests=buildRequests([first,second],options);
  assert.deepEqual(requests.map(r=>r.videoId),[first.id,second.id]);
  assert.equal(requests[0].format,'mp3');
  assert.throws(()=>buildRequests([first,second],{...options,segment:{startSeconds:0,endSeconds:30}}));
});
test('download size formatting',()=>{
  assert.equal(formatBytes(1024),'1.0 KiB');
  assert.equal(formatBytes(0),'0 B');
});

test('quick queue download preserves order and uses the requested format', () => {
  const videos = [first, second, first];
  for (const [mode, format] of [['video','mp4'], ['mp3','mp3']]) {
    const requests = buildQueueDownloadRequests(videos, mode);
    assert.deepEqual(requests.map(r => r.videoId), [first.id, second.id]);
    assert.deepEqual(requests.map(r => r.title), [first.title, second.title]);
    assert.ok(requests.every(r => r.mode === mode && r.format === format &&
      r.fragments === 2 && r.rateLimitKiB === 0 && r.segment === undefined && r.profileId === undefined));
  }
  assert.throws(() => buildQueueDownloadRequests([], 'video'));
  assert.throws(() => buildQueueDownloadRequests([{id:'invalid',title:'Invalid'}], 'mp3'));
});

test('MP3 requests retain per-video playlist names including quick and segment downloads', () => {
  const named = withPlaylistName([first], '  재생목록 A  ');
  const other = withPlaylistName([second], '재생목록 B');
  const options = {mode:'mp3',format:'mp4',fragments:2,rateLimitKiB:0};
  assert.deepEqual(buildRequests([...named,...other],options).map(r=>r.playlistName),['재생목록 A','재생목록 B']);
  assert.equal(buildQueueDownloadRequests(named,'mp3')[0].playlistName,'재생목록 A');
  assert.equal(buildRequests(named,{...options,segment:{startSeconds:0,endSeconds:30}})[0].playlistName,'재생목록 A');
  assert.equal(buildRequests([first],options)[0].playlistName,undefined);
  assert.equal(buildQueueDownloadRequests(named,'video')[0].playlistName,undefined);
  assert.equal(appendUnique([first],named)[0].playlistName,'재생목록 A');
  assert.equal(appendUnique(named,withPlaylistName([first],'다른 목록'))[0].playlistName,'재생목록 A');
});

test('separate VOD and MP3 actions preserve output and segment choices', () => {
  const segment = {startSeconds:5,endSeconds:20};
  const video = buildRequests([first],{mode:'video',format:'webm',segment})[0];
  const audio = buildRequests(withPlaylistName([first],'Album'),{mode:'mp3',format:'webm',segment})[0];
  assert.deepEqual([video.mode,video.format,video.segment],['video','webm',segment]);
  assert.deepEqual([audio.mode,audio.format,audio.segment,audio.playlistName],['mp3','mp3',segment,'Album']);
  assert.equal(video.fragments,2);
  assert.equal(audio.rateLimitKiB,0);
});
