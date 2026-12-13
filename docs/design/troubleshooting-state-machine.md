- Backlog: **인지,수집된 이슈 대기열. 당장 오늘 바로 해결에 착수하지 않는 상태
- Todo: 이번 작업 단위로 해결하기로 확정하고 **착수 대기 중인 상태.
- In Progress: 실제 원인 분석 및 해결 작업을 **진행 중인 상태.
- Resolved: **원인 파악과 해결조치(코드수정, 설정 변경, 재현 검증 등)가 완료된 상태.
- Closed: 해결 결과가 충분히 검정,안정화되어 최종 종결된 상태

| 현재상태    | 허용되는 다음 상태  | 허용 조건/비고                                                     |
|-------------|---------------------|--------------------------------------------------------------------|
| Backlog     | Todo                | -                                                                  |
| Todo        | In Progress,Backlog | 시작 or 보류                                                       |
| In Progress | Resolved,Todo       | 해결 완료 or 중단/재조정                                           |
| Resolved    | Closed              | 종료는 100% 검증이 완료된 상태, 추가발생 이슈는 연관이슈로 재 등록 |
| Closed      |                     | 완전 잠금                                                          |

### Frontmatter 항목

```md
---
project: ""          # 필수: 프로젝트 식별자 (예: issue_house)
type: troubleshooting  # 필수: troubleshooting | learning_note | core_tech (기본: troubleshooting)
title: ""            # 필수: 기록 제목
status: Backlog      # troubleshooting 전용: Backlog | Todo | In Progress | Resolved | Closed (기본: Backlog)
tags: []             # 선택: 태그 목록 (예: ["git", "security"])
visibility: private  # 필수: private | public (기본: private)
repo_url: ""         # 선택: 관련 저장소 URL
commit_sha: ""       # 선택: 관련 커밋 해시 (없으면 빈 문자열)
---

troubleshooting 본문

- ## 문제인식, ## Root Cause, ## Resolution, ## 교훈

learning_note

- ## 핵심 요약, ## 상세 내용, ## 참고 자료

core_tech

- ## 개요 및 역할, ## 핵심 로직 / 구조, ## 설계 포인트 및 트레이드오프
```
