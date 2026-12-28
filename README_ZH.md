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

简体中文 | [English](./README_EN.md) | [日本語](./README_JA.md)

## go-sail是什么？

**go-sail**是一个轻量的渐进式Web框架，使用Go语言实现。它并**不是重复造轮子的产物**，而是站在巨人的肩膀上，整合现有的优秀组件，旨在帮助使用者以最简单的方式构建稳定可靠的服务。
正如它的名字一般，你可以把它视作自己在Golang生态的一个开始。go-sail将助力你从轻出发，扬帆起航。

## 如何使用
> 推荐go version >= 1.23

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
当你看到终端如下图所示内容就表示服务启动成功了：

<img src="static/launch-screenshot.png" alt="launch.png" title="launch.png" width="600" />

## 示例
### 配置读取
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
### 链路日志追踪
```go
func UserRegisterSvc(c *gin.Context) {
  ...
  sail.LogTrace(c).Warn("log something...")
  ...
}
```
### JWT认证
- 颁发令牌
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
- 认证
```go
func UserInfoSvc(c *gin.Context) {
  ...
  ok, claims, err := sail.JWT().ValidToken(token)
  ...
}
```
### 组件
#### 响应器
```go
func UserInfoSvc(c *gin.Context) {
  sail.Response(c).Wrap(constants.ErrNone, resp).Send()
}
```

#### 数据库
- 读写分离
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
- 事务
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
#### 密码  
- RSA  
```go
sail.Password().RSAEncrypt(plaintext, publicKey) // Deprecated: PKCS #1 v1.5 加密不安全。新数据请使用 RSAEncryptOAEP。

sail.Password().RSADecrypt(encryptedStr, privateKey) // Deprecated: PKCS #1 v1.5 解密不安全。OAEP 密文请使用 RSADecryptOAEP。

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

### 计划任务
- 周期性的
```go
func TodoSomething() {
  fn := func() { ... }
  sail.Schedule("todoSomething", fn).Daily()
}
```
- 按时钟刻度对齐的周期任务
```go
func ScheduleStatistics(run func()) func() {
    return sail.Schedule("statistics", run).AlignToClock().EveryMinute()
}
```

在 10:03:27 注册上述任务，首个计划执行时间为 10:04:00。省略 `AlignToClock()` 时仍为 10:04:27。恰好在刻度上注册时等待下一个刻度，需要立即执行可叠加 `RunOnceImmediately()`。

- 仅影响固定周期方法，`RunAfter` 和 `RunAt` 沿用原有规则。以 Unix 纪元 UTC 为起点，`Every(7*time.Minute)` 跨小时仍保持 7 分钟的计划间隔。`Daily`、`Weekly`、`Monthly`、`Yearly` 仍为 24 小时、7 天、30 天、365 天。按本地日历执行请使用 `RunAt`。
- 错过多个刻度时只触发一次，然后等待下一个未来刻度。时钟回拨时保留已排定的下一刻度，避免本次调度重复派发。长周期等待每分钟复核系统时间。
- 对齐不依赖 Redis。各实例按各自系统时钟调度，实际启动时间可能有偏差。可叠加 `WithoutOverlapping()` 防止并发重叠，不能由此保证每个刻度全局仅执行一次。

- Linux Crontab风格的
```go
func TodoSomething() {
  fn := func() { ... }
  sail.Schedule("todoSomething", fn).RunAt("*/5 * * * *")
}
```
- 防止任务重叠
```go
func TodoSomething() {
  fn := func() { ... }
  sail.Schedule("todoSomething", fn).WithoutOverlapping().RunAt("*/5 * * * *")
}
```

需要感知租约失效时，使用 `sail.ScheduleWithContext`。在设置触发时间或调用 `RunOnceImmediately()` 前配置锁参数。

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

- 调度器沿用 `sail.SetRedisClient(client).ForSchedule()`，未指定时使用默认 Redis。普通任务无需启用 Redis。
- `WithoutOverlapping()` 和带参数的版本均使用 RedisLockerV2。锁被占用时跳过本次触发，不排队。互斥只覆盖执行期间，同一时间窗口内可能先后执行多次。
- 将回调的 ctx 传给数据库或 HTTP 请求。丢锁时通过 `context.Cause(ctx)` 获取原因。旧版 `func()` 回调无法感知丢锁。关键写入仍需幂等或版本检查。
- 返回的取消函数停止后续调度，已运行的任务继续续期直至结束或丢锁。回调错误会记录日志。手动调用传入 `mandatory=true` 会绕过互斥。

### 分布式锁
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

V2 沿用 `sail.SetRedisClient(client).ForRedisLocker()` 的配置。默认租约为 10 秒，每秒批量续期。每次成功获取都有独立的所有者标识。两种用法都由框架续期。

回调模式会在函数返回或 panic 时尝试释放。使用 `TryWithLock` 可以只尝试一次，锁被占用时返回 `sail.ErrLockNotAcquired`。

```go
func WithOrder(ctx context.Context, key string, work func(context.Context) error) error {
    return sail.RedisLockerV2().WithLock(ctx, key, work,
        sail.WithTTL(30*time.Second),
        sail.WithRenewalInterval(5*time.Second),
        sail.WithAcquireTimeout(2*time.Second))
}
```

配置项可组合为 `[]sail.LockOption`。使用 `errors.Is` 判断错误，例如 `errors.Is(err, sail.ErrLockNotAcquired)`。其他错误包括 `sail.ErrInvalidLockOptions`、`sail.ErrLockLost`、`sail.ErrLockExpired`、`sail.ErrLockRenewalFailed`。正常释放后，`lease.Err()` 返回 `sail.ErrLockReleased`。

需要自行控制释放时机时，使用 `Acquire` 或只尝试一次的 `TryAcquire`。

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

- `sail.WithAcquireTimeout` 只限制等锁时间。传入的父 ctx 覆盖整个业务生命周期。默认在竞争时每 100 毫秒重试，Redis 错误直接返回。
- `sail.WithTTL` 接受至少 4 毫秒的整毫秒值。默认续期间隔取 1 秒与 TTL/4 中较小值，也可用 `sail.WithRenewalInterval` 设置为 1 毫秒至 TTL/3。
- 续期无法确认、所有者改变或自上次成功请求发出后达到 TTL 的 80% 时，框架取消业务 ctx。用 `context.Cause(ctx)` 或 `lease.Err()` 查看原因。回调退出后再释放，不能让受保护的任务脱离回调继续运行。
- 取消不会撤销已提交的写入。关键操作仍需资源端版本检查或幂等约束。回调成功后解锁也可能报错，请勿据此直接重放业务。

## 文档
[https://go-sail.dev](https://go-sail.dev)  

## 在线示例  
[https://nav.go-sail.dev](https://nav.go-sail.dev)  

## 功能特性
- [x] HTTP响应器
  - 统一响应字段
  - 管理HTTP状态码
  - 管理业务码
- [x] 组件库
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
- [x] 服务注册与发现
  - Nacos
  - Etcd
- [x] 工具类
  - 加解密
  - 文件
  - ip
  - 字符串
  - 随机数
  - 日期时间
  - ...
- [x] 日志收集与导出
  - 本地文件
  - 导出器
    - Redis
    - Kafka
    - Nats
- [x] 计划任务
  - 可取消的
  - 一次性的
  - 周期性的
  - 按时钟刻度对齐的周期任务
  - Linux Crontab风格的
  - 防止任务重叠
- [x] 遥测与可观测性
  - 调用链追踪
  - Prometheus
  - Pprof
  - 日志导出器
  - 性能监测
    - Prometheus
    - Pprof
  - 分布式分位数统计
    - P99
    - P90
    - ...
    - P(N)
- [x] 接口错误码
  - 动态注入
  - 国际化
- [x] 基于Redis的分布式锁
  - 阻塞式
  - 非阻塞式
- [x] 接口文档
  - Redocly
  - Swagger
- [x] 配置管理
  - File
  - Etcd
  - Nacos

#### 其他插件
[README.md](plugins/README.md)

## 基准测试
```shell
ulimit -n 65535 && sh run_benchmark.sh
```  
测试结果（真实的HTTP请求）  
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


## 大感谢
感谢在体验、使用过程中提出宝贵建议和意见以及提供过其他各种帮助的各位小伙伴！
- 配置模块化优化建议 [@fujilin](https://github.com/fujilin)
- 响应器语法糖增强优化建议 [@lichuanzhang](https://github.com/lichuanzhang)
- Logo美化 [@ShuaiRen34](https://twitter.com/ShuaiRen34)

## 其他
- 欢迎大家提PR: [pull request](https://github.com/keepchen/go-sail/compare)
- 欢迎大家提出自己的想法: [issue](https://github.com/keepchen/go-sail/issues/new/choose)
- 感谢你的star如果你喜欢这个项目的话 :)

## 使用案例  
<table style="text-align: center">
    <thead>
        <tr>
            <td style="border: 1px solid black; padding: 8px;">图标</td>
            <td style="border: 1px solid black; padding: 8px;">地址</td>
            <td style="border: 1px solid black; padding: 8px;">类别</td>
            <td style="border: 1px solid black; padding: 8px;">行业</td>
        </tr>
    </thead>
    <tbody>
        <tr style="height:200px">
            <td style="border: 1px solid black; padding: 8px;">
              <img src="static/usecases/fsx120-logo.jpg" alt="fsx120.cn" width="200" title="某科室患者档案系统"/>
            </td>
            <td style="border: 1px solid black; padding: 8px;">
                <a href="https://fsx120.cn?ref=go-sail" target="_blank">https://fsx120.cn</a>
            </td>
            <td style="border: 1px solid black; padding: 8px;">
                网站
            </td>
            <td style="border: 1px solid black; padding: 8px;">
                医疗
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
                网站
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
                网站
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
                Telegram小程序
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
                微信小程序
            </td>
            <td style="border: 1px solid black; padding: 8px;">
                生活服务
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
                网站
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
                网站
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
                网站
            </td>
            <td style="border: 1px solid black; padding: 8px;">
                Web3 GameFi
            </td>
        </tr>
    </tbody>
</table>

## 赞助  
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

## Star历史  
<a href="https://www.star-history.com/?repos=keepchen%2Fgo-sail&type=date&legend=top-left">
 <picture>
   <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/chart?repos=keepchen/go-sail&type=date&theme=dark&legend=top-left&sealed_token=MZ3BICVPpSEVxgP9pzFBz0-IDj5VeY9NVzYp38L3wBtIrmYekmeVw58Iakwrc_WK4BzbIzDasZQgW_mR35ca9Sik-tK2yoOfkt0kiJWeD5AyS3YgcEWsaw" />
   <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/chart?repos=keepchen/go-sail&type=date&legend=top-left&sealed_token=MZ3BICVPpSEVxgP9pzFBz0-IDj5VeY9NVzYp38L3wBtIrmYekmeVw58Iakwrc_WK4BzbIzDasZQgW_mR35ca9Sik-tK2yoOfkt0kiJWeD5AyS3YgcEWsaw" />
   <img alt="Star History Chart" src="https://api.star-history.com/chart?repos=keepchen/go-sail&type=date&legend=top-left&sealed_token=MZ3BICVPpSEVxgP9pzFBz0-IDj5VeY9NVzYp38L3wBtIrmYekmeVw58Iakwrc_WK4BzbIzDasZQgW_mR35ca9Sik-tK2yoOfkt0kiJWeD5AyS3YgcEWsaw" />
 </picture>
</a>