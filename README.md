<div align="center">
    <h1><img src="static/sailboat-solid-colorful.svg" alt="sailboat-solid" title="sailboat-solid" width="300" /></h1>
</div>

[![Go](https://github.com/keepchen/go-sail/actions/workflows/go.yml/badge.svg)](https://github.com/keepchen/go-sail/actions/workflows/go.yml)
[![CodeQL](https://github.com/keepchen/go-sail/actions/workflows/codeql.yml/badge.svg)](https://github.com/keepchen/go-sail/actions/workflows/codeql.yml)
[![golangci-lint](https://github.com/keepchen/go-sail/actions/workflows/golangci-lint.yml/badge.svg?branch=main&event=push)](https://github.com/keepchen/go-sail/actions/workflows/golangci-lint.yml)
[![codecov](https://codecov.io/github/keepchen/go-sail/graph/badge.svg?token=UNLOORRJHA)](https://codecov.io/github/keepchen/go-sail)
[![Dependabot Status](https://img.shields.io/badge/dependabot-active-brightgreen?logo=dependabot)](https://github.com/keepchen/go-sail/security/dependabot)
[![Snyk Security](https://img.shields.io/badge/Snyk-Secure-blueviolet?logo=snyk)](https://snyk.io/test/github/keepchen/go-sail)
[![LICENSE: MIT](https://img.shields.io/github/license/keepchen/go-sail.svg?style=flat)](LICENSE)  

[![LATEST_VERSION](https://img.shields.io/github/v/tag/keepchen/go-sail?color=ff0000&amp;&amp;logo=go&amp;label=LATEST_VERSION)](https://github.com/keepchen/go-sail/tags)  

English | [简体中文](./README.md) | [日本語](./README_JA.md)

## Whats the go-sail?

**go-sail** is a lightweight progressive web framework implemented using Go language. **It is not the product of reinventing the wheel**, but stands on the shoulders of giants and integrates existing excellent components to help users build stable and reliable services in the simplest way.
As its name suggests, you can regard it as the beginning of your own journey in the Golang ecosystem. go-sail will help you start lightly and set sail.

## How to use
> go version >= 1.23

> go get -u github.com/keepchen/go-sail/v3

```go
import (
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/keepchen/go-sail/v3/sail"
    "github.com/keepchen/go-sail/v3/sail/config"
)

var (
    conf = &config.Config{}
    registerRoutes = func(ginEngine *gin.Engine) {
        ginEngine.GET("/hello", func(c *gin.Context){
            c.String(http.StatusOK, "%s", "hello, world!")
        })
    }
)

func main() {
    sail.WakeupHttp("go-sail", conf).Hook(registerRoutes, nil, nil).Launch()
}
```
Console screenshot after launched like this:

<img src="static/launch-screenshot.png" alt="launch.png" title="launch.png" width="600" />


## Examples
### Configuration
```go
parseFn := func(content []byte, viaWatch bool){
    fmt.Println("config content: ", string(content))
    if viaWatch {
        //reload config...
    }
}
etcdConf := etcd.Conf{
	Endpoints: []string{""},
	Username: "",
	Password: "",
}
key := "go-sail.config.yaml"

sail.Config(parseFn).ViaEtcd(etcdConf, key).Parse(parseFn)
```
### Log trace
```go
func UserRegisterSvc(c *gin.Context) {
  ...
  sail.LogTrace(c).Warn("log something...")
  ...
}
```
### JWT authentication
- Issue token
```go
func UserLoginSvc(c *gin.Context) {
  ...
  uid := "user-1000"
  exp := time.Now().Add(time.Hour * 24).Unix()
  otherFields := map[string]interface{}{
      "nickname": "go-sail",
      "avatar": "https://go-sail.dev/assets/avatar/1.png",
      ...
  }
  ok, token, err := sail.JWT().MakeToken(uid, exp, otherFields)
  ...
}
```
- Authentication
```go
func UserInfoSvc(c *gin.Context) {
  ...
  ok, claims, err := sail.JWT().ValidToken(token)
  ...
}
```
### Components
#### Responder
```go
func UserInfoSvc(c *gin.Context) {
  sail.Response(c).Wrap(constants.ErrNone, resp).Send()
}
```

#### Database
- Read / Write
```go
func UserInfoSvc(c *gin.Context) {
  uid := "user-1000"
  var user models.User
  //READ: query user info
  sail.GetDBR().Where("uid = ?", uid).First(&user)
  ...
  //WRITE: update user info
  sail.GetDBW().Model(&models.User{}).
      Where("uid = ?", uid).
      Updates(map[string]interface{}{
          "avatar": "https://go-sail.dev/assets/avatar/2.png"
      })
}
```
- Transaction
```go
func UserInfoSvc(c *gin.Context) {
  uid := "user-1000"
  err := sail.GetDBW().Transaction(func(tx *gorm.DB){
      e1 := tx.Model(&models.User{}).
              Where("uid = ?", uid).
              Updates(map[string]interface{}{
                  "avatar": "https://go-sail.dev/assets/avatar/2.png"
              }).Error
      if e1 != nil {
          return e1
      }
      e2 := tx.Create(&models.UserLoginHistory{
                Uid: uid,
                ...
              }).Error
      return e2
  })
}
```
#### Redis
```go
func UserInfoSvc(c *gin.Context) {
  ...
  sail.GetRedis().Set(ctx, "go-sail:userInfo", "user-1000", time.Hour*24).Result()
  ...
}
```  

#### Password  
- RSA
```go
sail.Password().RSAEncrypt(plaintext, publicKey) // Deprecated: PKCS #1 v1.5 encryption is unsafe. Use EncryptOAEP for new data.

sail.Password().RSADecrypt(encryptedStr, privateKey) // Deprecated: PKCS #1 v1.5 decryption is unsafe. Use DecryptOAEP for OAEP ciphertext.

sail.Password().RSAEncryptOAEP(plaintext, publicKey)

sail.Password().RSADecryptOAEP(encryptedStr, privateKey)
```  
- Bcrypt
```go
sail.Password().BcryptHashMake(plaintext)

sail.Password().BcryptHashCheck(plaintext, hash)
```  
- Argon2
```go
sail.Password().Argon2HashMake(plaintext)

sail.Password().Argon2HashCheck(plaintext, hash)
```  
- Aes
```go
sail.Password().AesGCMEncrypt(plaintext, key)

sail.Password().AesGCMDecrypt(ciphertext, key)
``` 
- SM4
```go
sail.Password().SM4GCMEncrypt(plaintext, key)

sail.Password().SM4GCMDecrypt(ciphertext, key)
```

### Task schedule
- Interval
```go
func TodoSomething() {
  fn := func() { ... }
  sail.Schedule("todoSomething", fn).Daily()
}
```
- Clock-aligned intervals
```go
func ScheduleStatistics(run func()) func() {
    return sail.Schedule("statistics", run).AlignToClock().EveryMinute()
}
```

If you register this task at 10:03:27, the first scheduled run is at 10:04:00. Without `AlignToClock()`, it runs at 10:04:27. Registering exactly on a boundary schedules the first run for the next boundary. Add `RunOnceImmediately()` to run once at registration too.

- Alignment applies only to fixed intervals. `RunAfter` and `RunAt` keep their existing behavior. Intervals are measured from the Unix epoch (UTC), so `Every(7*time.Minute)` keeps seven minutes between scheduled runs even across the hour. `Daily`, `Weekly`, `Monthly`, and `Yearly` still mean 24 hours, 7 days, 30 days, and 365 days. Use `RunAt` for local calendar schedules.
- If several ticks are missed, the scheduler fires once and resumes at the next future boundary. If the clock moves backward, the scheduler keeps its pending target to avoid replaying ticks. During long waits, it checks the system clock once a minute.
- Alignment works without Redis. Each instance uses its own clock, so actual start times can vary. Add `WithoutOverlapping()` to prevent concurrent runs. Multiple instances may still run sequentially within the same interval.

- Linux Crontab style
```go
func TodoSomething() {
  fn := func() { ... }
  sail.Schedule("todoSomething", fn).RunAt("*/5 * * * *")
}
```
- Prevent overlapping runs
```go
func TodoSomething() {
  fn := func() { ... }
  sail.Schedule("todoSomething", fn).WithoutOverlapping().RunAt("*/5 * * * *")
}
```

Use `sail.ScheduleWithContext` to detect lease loss. Configure lock options before choosing a trigger or calling `RunOnceImmediately()`.

```go
func ScheduleSettlement(run func(context.Context) error) func() {
    return sail.ScheduleWithContext("settlement", run).
        AlignToClock().
        WithoutOverlappingWithOptions(
            sail.WithTTL(30*time.Second),
            sail.WithRenewalInterval(5*time.Second),
        ).
        EveryMinute()
}
```

- The scheduler uses the client configured with `sail.SetRedisClient(client).ForSchedule()` or the default Redis client. Tasks without overlap protection do not require Redis.
- Both `WithoutOverlapping()` and `WithoutOverlappingWithOptions()` use RedisLockerV2. If the lock is busy, the scheduler skips the run without queuing it. The lock covers only the execution period, so several runs can complete in the same time window.
- Pass the callback's `ctx` to database and HTTP calls. Check `context.Cause(ctx)` if the lease is lost. Legacy `func()` callbacks cannot detect lease loss. Protect critical writes with idempotency or version checks.
- The returned cancel function stops future runs. Active tasks keep renewing their leases until they finish or lose ownership. The scheduler logs callback errors. Manual calls with `mandatory=true` bypass overlap protection.

### Distributed lock
```go
func UpdateUserBalance() {
  if !sail.RedisLocker().TryLock(key) {
      return false
  }
  defer sail.RedisLocker().Unlock(key)
  ...
}
```

#### RedisLockerV2

V2 uses the client configured with `sail.SetRedisClient(client).ForRedisLocker()`. The default lease lasts 10 seconds. Each acquisition gets a unique owner token. The framework automatically renews leases in batches every second by default for both APIs.

With the callback API, the framework attempts to release the lock when the callback returns or panics. Use `TryWithLock` for a single attempt. It returns `sail.ErrLockNotAcquired` if the lock is busy.

```go
func WithOrder(ctx context.Context, key string, work func(context.Context) error) error {
    return sail.RedisLockerV2().WithLock(ctx, key, work,
        sail.WithTTL(30*time.Second),
        sail.WithRenewalInterval(5*time.Second),
        sail.WithAcquireTimeout(2*time.Second))
}
```

Group options in a `[]sail.LockOption` slice. Check errors with `errors.Is`, for example `errors.Is(err, sail.ErrLockNotAcquired)`. Other errors include `sail.ErrInvalidLockOptions`, `sail.ErrLockLost`, `sail.ErrLockExpired`, and `sail.ErrLockRenewalFailed`. After a normal release, `lease.Err()` returns `sail.ErrLockReleased`.

To control when the lock is released, use `Acquire` or the single-attempt `TryAcquire`.

```go
func TryOrder(ctx context.Context, key string, work func(context.Context) error) (err error) {
    lease, err := sail.RedisLockerV2().TryAcquire(ctx, key)
    if err != nil {
        return err
    }
    defer func() { err = errors.Join(err, lease.Release()) }()
    return work(lease.Context())
}
```

- `sail.WithAcquireTimeout` limits only the wait for the lock. The parent context covers the entire operation. Waiting methods retry contention every 100 ms by default and return Redis errors immediately.
- `sail.WithTTL` accepts whole milliseconds with a minimum of 4 ms. The default renewal interval is the smaller of 1 second and TTL/4. Use `sail.WithRenewalInterval` to set an interval from 1 ms to TTL/3.
- The framework cancels the work context if it cannot confirm renewal, ownership changes, or 80% of the TTL has elapsed since it sent the last successful acquisition or renewal request. Check `context.Cause(ctx)` or `lease.Err()` for the cause. Finish all protected work before the callback returns and releases the lock.
- Cancellation cannot undo committed writes. Use version checks or idempotency at the resource being updated. Release can fail after the callback succeeds, so do not automatically repeat the operation on a release error.

## Documentation
[https://go-sail.dev](https://go-sail.dev)  

## Live demo  
[https://nav.go-sail.dev](https://nav.go-sail.dev)

## Features
- [x] HTTP Responder
    - Uniform Response Fields
    - Managing HTTP status codes
    - Management business code
- [x] Components
    - Database
    - Email
    - Jwt
    - Kafka
    - Logger
    - Nacos
    - Etcd
    - Nats
    - Redis
    - Valkey
- [x] Service Registration and Discovery
    - Nacos
    - Etcd
- [x] Toolkit
    - Encryption and Decryption
    - File
    - IP
    - String
    - Random number
    - Date and Time
    - ...
- [x] Log collection and export
    - Local files
    - Exporter
      - Redis
      - Kafka
      - Nats
- [x] Scheduled Tasks
    - Cancellable
    - Disposable
    - Periodic
    - Clock-aligned intervals
    - Linux Crontab style
    - Prevent overlapping runs
- [x] Telemetry and Observability
  - Call chain tracing
  - Prometheus
  - Pprof
  - Log Exporter
  - Performance monitor
    - Prometheus
    - Pprof
  - Distributed Quantile Statistics
    - P99
    - P90
    - ...
    - P(N)
- [x] API error codes
  - Dynamic injection
  - Internationalization
- [x] Distributed lock based on Redis
  - Blocking
  - None-Blocking
- [x] API Documentation
  - Redocly
  - Swagger
- [x] Configuration
  - File
  - Etcd
  - Nacos

#### Other Plugins
[README.md](plugins/README.md)

## Benchmark
```shell
ulimit -n 65535 && sh run_benchmark.sh
```  
Test results (real HTTP requests)  
```text
goos: darwin
goarch: amd64
pkg: github.com/keepchen/go-sail/v3
cpu: Intel(R) Core(TM) i7-9750H CPU @ 2.60GHz
BenchmarkGoSailParallel-12    88252    12898 ns/op    8860 B/op    92 allocs/op
BenchmarkGinParallel-12       96548    11722 ns/op    7187 B/op    82 allocs/op
PASS
ok    github.com/keepchen/go-sail/v3  3.663s
```  
![benchmark-result.png](static/benchmark-result.png)

## Big Thanks
Thank you to everyone who provided valuable suggestions and comments during the experience and use, as well as provided other kinds of help!
- Configuration modular optimization proposal [@fujilin](https://github.com/fujilin)
- Responder syntax sugar enhancement optimization proposal [@lichuanzhang](https://github.com/lichuanzhang)
- Logo beautification [@ShuaiRen34](https://twitter.com/ShuaiRen34)

## Other
- PR is welcome: [pull request](https://github.com/keepchen/go-sail/compare)
- Issue is welcome: [issue](https://github.com/keepchen/go-sail/issues/new/choose)
- Thank you for your star if you like this project :)

## Use cases
<table style="text-align: center">
    <thead>
        <tr>
            <td style="border: 1px solid black; padding: 8px;">Logo</td>
            <td style="border: 1px solid black; padding: 8px;">URL</td>
            <td style="border: 1px solid black; padding: 8px;">Category</td>
            <td style="border: 1px solid black; padding: 8px;">Industry</td>
        </tr>
    </thead>
    <tbody>
        <tr style="height:200px">
            <td style="border: 1px solid black; padding: 8px;">
              <img src="static/usecases/fsx120-logo.jpg" alt="fsx120.cn" width="200" title="Patient record system of a certain department"/>
            </td>
            <td style="border: 1px solid black; padding: 8px;">
                <a href="https://fsx120.cn?ref=go-sail" target="_blank">https://fsx120.cn</a>
            </td>
            <td style="border: 1px solid black; padding: 8px;">
                Website
            </td>
            <td style="border: 1px solid black; padding: 8px;">
                Medical
            </td>
        </tr>
        <tr style="height:200px">
            <td style="border: 1px solid black; padding: 8px;">
              <img src="static/usecases/sendflare.com.png" alt="sendflare.com" width="200"/>
            </td>
            <td style="border: 1px solid black; padding: 8px;">
                <a href="https://sendflare.com?ref=go-sail" target="_blank">https://sendflare.com</a>
            </td>
            <td style="border: 1px solid black; padding: 8px;">
                Website
            </td>
            <td style="border: 1px solid black; padding: 8px;">
                SaaS
            </td>
        </tr>
        <tr style="height:200px">
            <td style="border: 1px solid black; padding: 8px;">
              <img src="static/usecases/stardots-logo.png" alt="stardots.io" width="200"/>
            </td>
            <td style="border: 1px solid black; padding: 8px;">
                <a href="https://stardots.io?ref=go-sail" target="_blank">https://stardots.io</a>
            </td>
            <td style="border: 1px solid black; padding: 8px;">
                Website
            </td>
            <td style="border: 1px solid black; padding: 8px;">
                SaaS
            </td>
        </tr>
        <tr style="height:200px">
            <td style="border: 1px solid black; padding: 8px;">
              <img src="static/usecases/piggy-logo.jpg" alt="Piggy (telegram mini-game)" width="200" title="https://t.me/PiggyPiggyofficialbot"/>
            </td>
            <td style="border: 1px solid black; padding: 8px;">
              <a href="https://t.me/PiggyPiggyofficialbot" target="_blank">https://t.me/PiggyPiggyofficialbot</a>
            </td>
            <td style="border: 1px solid black; padding: 8px;">
                Telegram miniprogram
            </td>
            <td style="border: 1px solid black; padding: 8px;">
                Web3 GameFi
            </td>
        </tr>
        <tr style="height:200px">
            <td style="border: 1px solid black; padding: 8px;">
              <img src="static/usecases/miniprogram-hpp.png" alt="生活好评助手-小程序" width="200" />
            </td>
            <td style="border: 1px solid black; padding: 8px;">
              -
            </td>
            <td style="border: 1px solid black; padding: 8px;">
                Wechat miniprogram
            </td>
            <td style="border: 1px solid black; padding: 8px;">
                Lifestyle services
            </td>
        </tr>
        <tr style="height:200px">
            <td style="border: 1px solid black; padding: 8px;">
              <img src="static/usecases/fantaGoal-logo.png" alt="FantaGoal" width="200" />
            </td>
            <td style="border: 1px solid black; padding: 8px;">
              -
            </td>
            <td style="border: 1px solid black; padding: 8px;">
                Website
            </td>
            <td style="border: 1px solid black; padding: 8px;">
                Web3 GameFi
            </td>
        </tr>
        <tr style="height:200px">
            <td style="border: 1px solid black; padding: 8px;">
              <img src="static/usecases/wingoal-metaland.png" alt="WinGoal" width="200" />
            </td>
            <td style="border: 1px solid black; padding: 8px;">
              -
            </td>
            <td style="border: 1px solid black; padding: 8px;">
                Website
            </td>
            <td style="border: 1px solid black; padding: 8px;">
                Web3 GameFi
            </td>
        </tr>
        <tr style="height:200px">
            <td style="border: 1px solid black; padding: 8px;">
              <img src="static/usecases/pikaster-metaland.png" alt="Pikaster" width="200" />
            </td>
            <td style="border: 1px solid black; padding: 8px;">
              -
            </td>
            <td style="border: 1px solid black; padding: 8px;">
                Website
            </td>
            <td style="border: 1px solid black; padding: 8px;">
                Web3 GameFi
            </td>
        </tr>
    </tbody>
</table>

## Sponsors
<table style="text-align: center">
    <tr style="height:200px">
        <td style="border: 1px solid black; padding: 8px;">
          <a href="https://dartnode.com" target="_blank">
            <img src="static/sponsors/DartNode_Brand_Full/color_white_icon.png" alt="Powered by DartNode - Free VPS for Open Source" title="Powered by DartNode - Free VPS for Open Source" width="200" />
          </a>
        </td>
        <td style="border: 1px solid black; padding: 8px;">
          <a href="https://tempmail100.com" target="_blank">
            <img src="static/sponsors/tempmail100/tempmail100.com.png" alt="Secure and Anonymous Temp Mail Service" title="Secure and Anonymous Temp Mail Service" width="200" />
          </a>
        </td>
        <td style="border: 1px solid black; padding: 8px;">
          <a href="https://stardots.io" target="_blank">
            <img src="static/sponsors/stardots/stardots-logo.png" alt="Your All-in-One Image Hosting and Transformation Powerhouse" title="Your All-in-One Image Hosting and Transformation Powerhouse" width="200" />
          </a>
        </td>
    </tr>
</table>

## Star History  
<a href="https://www.star-history.com/?repos=keepchen%2Fgo-sail&type=date&legend=top-left">
 <picture>
   <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/chart?repos=keepchen/go-sail&type=date&theme=dark&legend=top-left&sealed_token=MZ3BICVPpSEVxgP9pzFBz0-IDj5VeY9NVzYp38L3wBtIrmYekmeVw58Iakwrc_WK4BzbIzDasZQgW_mR35ca9Sik-tK2yoOfkt0kiJWeD5AyS3YgcEWsaw" />
   <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/chart?repos=keepchen/go-sail&type=date&legend=top-left&sealed_token=MZ3BICVPpSEVxgP9pzFBz0-IDj5VeY9NVzYp38L3wBtIrmYekmeVw58Iakwrc_WK4BzbIzDasZQgW_mR35ca9Sik-tK2yoOfkt0kiJWeD5AyS3YgcEWsaw" />
   <img alt="Star History Chart" src="https://api.star-history.com/chart?repos=keepchen/go-sail&type=date&legend=top-left&sealed_token=MZ3BICVPpSEVxgP9pzFBz0-IDj5VeY9NVzYp38L3wBtIrmYekmeVw58Iakwrc_WK4BzbIzDasZQgW_mR35ca9Sik-tK2yoOfkt0kiJWeD5AyS3YgcEWsaw" />
 </picture>
</a>
