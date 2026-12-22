# PlayGo

![Demo image](doc/demo.png)
**PlayGo** is a simple streaming video player built with [Wails](https://wails.io/).

## Features
PlayGo supports a wide range of streaming protocols, local file formats, and online platforms.

### Supported Protocols
| Protocol | Video Codec | Audio Codec | Container |
|--|--|--|--|
| RTSP / RTSPS | H264, H265 | AAC | - |
| RTMP / RTMPS | H264, H265 | AAC | FLV |
| HTTP-FLV / HTTPS-FLV | H264 | AAC | FLV |
| HTTP-TS / HTTPS-TS | H264, H265 | AAC | TS |
| HTTP-MP4 / HTTPS-MP4 | H264 | AAC | MP4 |
| HLS / LL-HLS | H264, H265 | AAC | TS, fMP4 |
| SRT | H264, H265 | AAC | TS |
| WebRTC (WHEP) | H264, H265 | - | - |

### Local File Playback
| Extension | Video Codec | Audio Codec |
|--|--|--|
| `.flv` | H264 | AAC |
| `.ts` | H264, H265 | AAC |
| `.mp4` | H264 | AAC |
| `.h264` `.264` | H264 | - |
| `.h265` `.265` `.hevc` | H265 | - |

### Supported Platforms
The following platforms are supported via direct URL input.
| Platform | Service | Example |
|--|--|--|
| YouTube | Video | https://www.youtube.com/watch?v={videoID} |
| YouTube | Live | https://www.youtube.com/live/{videoID} |
| YouTube | Shorts | https://www.youtube.com/shorts/{videoID} |
| YouTube | Kids | https://www.youtubekids.com/watch?v={videoID} |
| YouTube | Music | https://music.youtube.com/watch?v={videoID} |
| TikTok | Video | https://www.tiktok.com/@{uniqueID}/video/{videoID} |
| TikTok | Live | https://www.tiktok.com/@{uniqueID}/live |
| Vimeo | Video | https://vimeo.com/{videoID} |
| Dailymotion | Video | https://www.dailymotion.com/video/{videoID} |
| KICK | Live | https://kick.com/{channelSlug} |
| KICK | Video | https://kick.com/{channelSlug}/videos/{uuid} |
| KICK | Clip | https://kick.com/{channelSlug}/clips/{clipID} |
| PeerTube | Video | https://peertube.org/w/{videoID} |
| ReelShort | Episode | https://www.reelshort.com[/{lang}]/episodes/episode-{episodeNumber}-{seriesName}-{bookID}-{chapterID} |
| GoodShort | Episode | https://www.goodshort.com/episode/{bookName}-{bookID}/{chapterName}-{chapterID} |
| EarthCam | Live | https://(www.\|my)earthcam.com/{...}/[?cam={cam}] |
| CIME | Live | https://ci.me/@{channelSlug}/live |
| CIME | VOD | https://ci.me/@{channelSlug}/vods/{vodID} |
| CIME | Clip | https://ci.me/clips/{clipID} |
| CHZZK | Live | https://chzzk.naver.com/live/{channelID} |
| CHZZK | Video | https://chzzk.naver.com/video/{videoNo} |
| CHZZK | Clip | https://chzzk.naver.com/clips/{clipID} |
| ~~NAVER TV~~ | ~~Live~~ | ~~[https://tv.naver.com/l/{liveNo}](https://tv.naver.com/l/{liveNo})~~ (Discontinued) |
| ~~NAVER TV~~ | ~~VOD~~ | ~~[https://tv.naver.com/v/{vodNo}](https://tv.naver.com/v/{vodNo})~~ (Discontinued) |
| ~~NAVER TV~~ | ~~Clip~~ | ~~[https://tv.naver.com/h/{clipNo}](https://tv.naver.com/h/{clipNo})~~ (Discontinued) |
| Shopping Live | Live | https://view.shoppinglive.naver.com/lives/{broadcastID} |
| Shopping Live | Replay | https://view.shoppinglive.naver.com/replays/{broadcastID} |
| Shopping Live | Short Clip | https://view.shoppinglive.naver.com/shortclips/{shortClipID} |
| WEBTOON | Cuts | https://comic.naver.com/cuts/v?id={cutsID} |
| NAVER | Clip | https://m.naver.com/shorts/[?seedMediaId={videoID}&serviceType=CLIP] |
| Panda TV | Live | https://www.pandalive.co.kr/play/{userID} |
| Popkon TV | Live | https://www.popkontv.com/live/view?castId={castID}&partnerCode={partnerCode} |
| Popkon TV | VOD | https://www.popkontv.com/vod/{vodID} |
| Popkon TV | Clip | https://www.popkontv.com/clip/{clipID} |
| SBS | Live | https://www.sbs.co.kr/live/{channelID} |
| SBS | AllVOD | https://allvod.sbs.co.kr/watch/{group}/{programID}/{mediaID} |
| SBS | Program | https://programs.sbs.co.kr/{section}/{programCode}/{group}/{menuID}/{mediaID} |
| KBS | On Air | https://onair.kbs.co.kr/index.html?sname=onair&stype=live&ch_code={channelCode}[&group_code={groupCode}] |
| KBS | VOD | https://vod.kbs.co.kr/index.html?source={source}&sname=vod&stype=vod&contents_id={contentsID}&program_code={programCode}&program_id={programID}&section_code={sectionCode}[&broadcast_complete_yn=N] |
| MBC | On Air | https://onair.imbc.com/?chid={channelID} |
| MBC | Mbic Live | https://onair.imbc.com/MbicPlay?channelid={channelID} |
| MBC | Editor's Pick | https://program.imbc.com/EditorPick/{cornerID}/{broadcastID} |
| MBC | Now Free | https://playvod.imbc.com/NowFree/FreePlay?bid={broadcastID} |
| MBC | VOD | https://playvod.imbc.com/Templete/{viewType}?bid={broadcastID} |
| EBS | On Air | https://www.ebs.co.kr/onair?mainTop&channelCodeString={channelCode} |
| EBS | VOD | https://www.ebs.co.kr/tv/show?prodId={prodID}&lectId={lectID} |
| EBS | News | https://news.ebs.co.kr/ebsnews/{menu}/{contentType}/{contentID}/H |
| JTBC | On Air | https://onair.jtbc.co.kr/ |
| JTBC | TV | https://tv.jtbc.co.kr/{type}/pr{programID}/pm{menuID}/{contentID}/view |
| JTBC | VOD | https://vod.jtbc.co.kr/player/{type}[/{id}]/{vodID} |
| JTBC | News | https://news.jtbc.co.kr/{type}/{articleIdx} |
| OBS | On Air | https://www.obs.co.kr/onair |
| OBS | VOD | https://www.obs.co.kr/program?id={programID}&menu=vod&vod={vodID}[&clip={clipID}] |
| OBS | News | https://www.obsnews.co.kr/news/articleView.html?idxno={idxNo} |
| TV CHOSUN | On Air | https://broadcast.tvchosun.com/onair/{channelName}.cstv[?bno={broadcastID}] |
| TV CHOSUN | VOD | https://vod.tvchosun.com/vod/{section}/{programID}/{episodeCode}/vod.cstv |
| TV CHOSUN | Program | https://broadcast.tvchosun.com/broadcast/program/{section}/{programID}/{episodeCode}/{viewType}/{contentID}.cstv |

### General Features
- Cross-platform support (Windows, macOS, Linux)
- Multi-tab streaming playback
- Simple and intuitive user interface
- Always on top

## Architecture
```mermaid
flowchart TB
    subgraph WAILS[Wails v3]
        direction TB
        subgraph FE[Frontend]
            direction LR
            JS -->|fMP4| MSE
        end

        FE <--> SVC[PlayerService]
    end

    subgraph STREAM
        direction LR
        ROUTE --> PLATFORM
        PLATFORM --> PROTOCOL
        PROTOCOL --> FORMAT
        FORMAT --> CODEC
    end

    subgraph COMMON[" "]
        direction LR
        WEBSTEALTH
        SECURE

        WEBSTEALTH ~~~ SECURE
    end

    WAILS <--> STREAM
    STREAM -.-> COMMON
```

## Build
To build the application, make sure [Wails](https://wails.io/) is installed:
```bash
wails3 build
```

## Running on Linux
On Linux, you may need to install additional packages like `gstreamer1.0-plugins-bad`.

For example, on Debian/Ubuntu-based systems:
```bash
sudo apt-get install gstreamer1.0-plugins-bad
```