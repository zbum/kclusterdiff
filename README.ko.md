# kclusterdiff

두 개의 Kubernetes 클러스터 간의 리소스 차이를 비교하는 도구입니다.

## 주요 기능

- Pods, Deployments, Ingresses, CronJobs, Services를 두 클러스터 간에 비교
- 특정 네임스페이스 또는 모든 네임스페이스 지원
- 다양한 출력 형식 (테이블, JSON, YAML)
- 사용하기 쉬운 CLI 인터페이스
- 상세한 비교 보고서

## 설치

### 사전 요구사항

- Go 1.21 이상
- Make (다중 플랫폼 빌드용)
- 두 개의 Kubernetes 클러스터 접근 권한
- 두 클러스터에 대한 유효한 kubeconfig 파일

### 소스에서 빌드

#### 빠른 빌드 (현재 플랫폼만)
```bash
git clone <repository-url>
cd kclusterdiff
go mod tidy
go build -o kclusterdiff
```

#### Makefile을 사용한 모든 플랫폼 빌드
```bash
git clone <repository-url>
cd kclusterdiff

# 모든 지원 플랫폼 빌드 (Linux, macOS, Windows - AMD64, ARM64)
make build-all

# 또는 특정 플랫폼만 빌드
make build-linux-amd64
make build-darwin-arm64
make build-windows-amd64

# 체크섬과 함께 릴리즈 아카이브 생성
make release
```

#### 사용 가능한 빌드 타겟
- `make build-all` - 모든 플랫폼 빌드
- `make build-linux-amd64` - Linux AMD64 빌드
- `make build-linux-arm64` - Linux ARM64 빌드
- `make build-darwin-amd64` - macOS AMD64 빌드
- `make build-darwin-arm64` - macOS ARM64 빌드 (Apple Silicon)
- `make build-windows-amd64` - Windows AMD64 빌드
- `make build-windows-arm64` - Windows ARM64 빌드
- `make release` - 모든 플랫폼 빌드 및 릴리즈 아카이브 생성
- `make checksums` - 모든 바이너리에 대한 SHA256 체크섬 생성
- `make help` - 사용 가능한 모든 타겟 보기

## 사용법

### 기본 사용법

```bash
# 두 클러스터 간의 모든 리소스 비교
./kclusterdiff compare all

# 특정 리소스 타입 비교
./kclusterdiff compare pods
./kclusterdiff compare deployments
./kclusterdiff compare ingresses
./kclusterdiff compare cronjobs
./kclusterdiff compare services
```

### 고급 사용법

```bash
# 각 클러스터에 대한 kubeconfig 파일 지정
./kclusterdiff compare pods --kubeconfig1 /path/to/cluster1-config --kubeconfig2 /path/to/cluster2-config

# 특정 kubectl 컨텍스트 사용
./kclusterdiff compare deployments --context1 dev --context2 prod

# 특정 네임스페이스의 리소스 비교
./kclusterdiff compare pods --namespace default

# 다른 형식으로 출력
./kclusterdiff compare all --output json
./kclusterdiff compare all --output yaml
```

### 명령줄 옵션

- `--kubeconfig1`: 클러스터 1용 kubeconfig 파일 경로
- `--kubeconfig2`: 클러스터 2용 kubeconfig 파일 경로
- `--context1`: 클러스터 1용 kubectl 컨텍스트 이름
- `--context2`: 클러스터 2용 kubectl 컨텍스트 이름
- `--namespace`: 비교할 특정 네임스페이스 (기본값: 모든 네임스페이스)
- `--output`: 출력 형식 - table, json, yaml (기본값: table)
- `--config`: 설정 파일 경로

## 설정

`~/.kclusterdiff.yaml`에 설정 파일을 생성하여 기본값을 설정할 수 있습니다:

```yaml
kubeconfig1: /path/to/cluster1-config
kubeconfig2: /path/to/cluster2-config
context1: dev
context2: prod
namespace: ""
output: table
```

## 예시

### 기본 네임스페이스의 Pod 비교

```bash
./kclusterdiff compare pods --namespace default --context1 dev --context2 prod
```

### JSON 출력으로 모든 리소스 비교

```bash
./kclusterdiff compare all --output json --kubeconfig1 ~/.kube/config-cluster1 --kubeconfig2 ~/.kube/config-cluster2
```

### 모든 네임스페이스의 Deployments 비교

```bash
./kclusterdiff compare deployments --context1 staging --context2 production
```

## 출력

도구는 다음과 같은 상세한 비교 결과를 제공합니다:

- 클러스터 1에만 존재하는 리소스
- 클러스터 2에만 존재하는 리소스
- 두 클러스터 모두에 존재하지만 차이가 있는 리소스
- 각 리소스에 대한 상세 정보 (상태, 레플리카, 이미지 등)

## 지원하는 리소스 타입

- **Pods**: 상태, 준비도, 나이, 컨테이너 이미지, 노드 할당
- **Deployments**: 레플리카 수, 상태, 이미지, 업데이트 전략
- **Ingresses**: 클래스, 호스트, 주소, 어노테이션
- **CronJobs**: 스케줄, 일시정지 상태, 마지막 실행, 컨테이너 이미지
- **Services**: 타입, 클러스터 IP, 외부 IP, 포트, 셀렉터

## 빌드된 바이너리

`dist/` 디렉토리에서 다음 플랫폼용 바이너리를 찾을 수 있습니다:

- `kclusterdiff-linux-amd64` (Linux AMD64)
- `kclusterdiff-linux-arm64` (Linux ARM64)
- `kclusterdiff-darwin-amd64` (macOS Intel)
- `kclusterdiff-darwin-arm64` (macOS Apple Silicon)
- `kclusterdiff-windows-amd64.exe` (Windows AMD64)
- `kclusterdiff-windows-arm64.exe` (Windows ARM64)

각 바이너리에는 SHA256 체크섬과 tar.gz 아카이브가 함께 제공됩니다.

## 기여하기

1. 저장소를 포크합니다
2. 기능 브랜치를 생성합니다
3. 변경사항을 만듭니다
4. 해당하는 경우 테스트를 추가합니다
5. 풀 리퀘스트를 제출합니다

## 라이선스

이 프로젝트는 MIT 라이선스 하에 있습니다.

## 문제 해결

### 일반적인 문제

1. **kubeconfig 파일을 찾을 수 없음**
   - `--kubeconfig1`과 `--kubeconfig2` 옵션을 사용하여 명시적으로 경로를 지정하세요
   - 또는 `~/.kube/config`에 기본 kubeconfig 파일이 있는지 확인하세요

2. **클러스터에 연결할 수 없음**
   - kubectl 컨텍스트가 올바른지 확인하세요: `kubectl config get-contexts`
   - 클러스터에 대한 접근 권한이 있는지 확인하세요

3. **권한 오류**
   - 클러스터에서 리소스를 읽을 수 있는 권한이 있는지 확인하세요
   - RBAC 설정을 확인하세요

### 디버깅

더 자세한 정보를 위해 다음을 시도해보세요:

```bash
# 특정 리소스 타입만 비교하여 문제 격리
./kclusterdiff compare pods --namespace default

# 다른 출력 형식으로 결과 확인
./kclusterdiff compare all --output json
```

## 변경 로그

### v1.0.0
- 초기 릴리즈
- Pods, Deployments, Ingresses, CronJobs, Services 비교 지원
- 다중 플랫폼 바이너리 지원
- CLI 인터페이스 및 설정 파일 지원
