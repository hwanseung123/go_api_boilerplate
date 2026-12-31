#!/usr/bin/env bash
ENV_FILE=".env"
# [x]: check .env
if [[ -f "${ENV_FILE}" ]]; then
    set -a
    source "${ENV_FILE}"
    echo "${WORK_DIR}"
    set +a
    echo "loaded env file: "$ENV_FILE""
else
    echo "not found env file: "${WORK_DIR}"" >&2
fi
# [x]: check seed file
SEED_FILE="01_user.sql"
cd "app/db/seeds"
if [[ -f "${SEED_FILE}" ]]; then
    echo "seed file: "$SEED_FILE""
else
    echo "not found seed file: "${SEED_FILE}"" >&2
fi
# 데이터 시드 적재 쉘스크립트 작성하기
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -c "SELECT version();"
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f "${SEED_FILE}"
echo "Seed completed."

#  컨테이너를 한번 띄우고 실행과 동시에 종료되면 컨테이너가 삭제
# 1. docker compose --profile tools run --rm seeder
# seed.sh 내부에서 어느줄에서 멈췄는지 추적 (근데 이거쓰나 안쓰나 다를게 없다.. 어차피 컨테이너에서 한번띄워지고 종료되는거라서 로그를 볼수가 없음)
# 2. docker compose --profile tools run --rm --entrypoint /bin/sh seeder -c "chmod +x ./app/db/seed.sh && sh -x ./app/db/seed.sh"

# 그냥 위에 명령어로 컨테이너 한번 띄우고 psql 단계에서 에러검증하는게 더빠르다.
# 기존에 쉘 스크립트 단에서는 아래 명령어로 디버깅 진행하고
# 쉘스크립트 연동 완료되면 바로 psql 부분은 1번에서 디버깅 진행

# 즉 정리하면
# 1번은 psql 로그 디버깅 용
# 2번은 쉘스크립트 로그 디버깅용 

