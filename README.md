### 테스트 데이터 적재 및 확인

1. **테스트용 키 적재** (`session:*` 5,000개 + 무관한 `other:*` 5,000개, 총 10,000개)

```bash
docker compose exec -T redis-a sh -c '
  redis-cli --pipe <<EOF
$(awk "BEGIN { for(i=1;i<=5000;i++) { printf \"SET session:%d v\\r\\nSET other:%d v\\r\\n\", i, i } }")
EOF
'

# 전체 키 개수 확인 (기대값: 10000)
docker compose exec redis-a redis-cli DBSIZE
# => 10000
# session:* 패턴 키 개수 확인 (기대값: 5000)
docker compose exec redis-a redis-cli --scan --pattern "session:*" | wc -l
# => 5000
시드 예시처럼 session:i와 other:i를 각각 5,000개씩 넣었다면 DBSIZE가 10000, session:*이 5000이어야 합니다.