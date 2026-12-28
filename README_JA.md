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

日本語 | [简体中文](./README.md) | [English](./README_EN.md)

## go-sailとは？

**go-sail**はGo言語で実装された軽量プログレッシブWebフレームワークです。**新たに車輪の再発明をしたのではなく**、巨人の肩の上に立ち、既存の優れたコンポーネントを統合し、最もシンプルな方法でユーザーが安定した信頼性の高いサービスを構築するのを支援します。
その名前が示す通り、Go 言語エコシステムの冒険の始まりとしてお使いください。go-sailは、軽やかに新しい航海へとあなたを導きます。

## 使い方
> goバージョン >= 1.23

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
このように起動した後のコンソール画面例：

<img src="static/launch-screenshot.png" alt="launch.png" title="launch.png" width="600" />


## 使用例
### 設定
```go
parseFn := func(content []byte, viaWatch bool){
    fmt.Println("config content: ", string(content))
    if viaWatch {
        //設定ファイルを再読込...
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
### ログトレース
```go
func UserRegisterSvc(c *gin.Context) {
  ...
  sail.LogTrace(c).Warn("ログ出力例...")
  ...
}
```
### JWT認証
- トークン発行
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
- 認証
```go
func UserInfoSvc(c *gin.Context) {
  ...
  ok, claims, err := sail.JWT().ValidToken(token)
  ...
}
```
### コンポーネント
#### レスポンダー
```go
func UserInfoSvc(c *gin.Context) {
  sail.Response(c).Wrap(constants.ErrNone, resp).Send()
}
```

#### データベース
- 読み取り / 書き込み
```go
func UserInfoSvc(c *gin.Context) {
  uid := "user-1000"
  var user models.User
  //読み取り: ユーザー情報取得
  sail.GetDBR().Where("uid = ?", uid).First(&user)
  ...
  //書き込み: ユーザー情報更新
  sail.GetDBW().Model(&models.User{}).
      Where("uid = ?", uid).
      Updates(map[string]interface{}{
          "avatar": "https://go-sail.dev/assets/avatar/2.png"
      })
}
```
- トランザクション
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

#### パスワード  
- RSA
```go
sail.Password().RSAEncrypt(plaintext, publicKey) // Deprecated: PKCS #1 v1.5 による暗号化は安全ではありません。新しいデータには RSAEncryptOAEP を使用してください。

sail.Password().RSADecrypt(encryptedStr, privateKey) // Deprecated: PKCS #1 v1.5 による復号は安全ではありません。OAEP 暗号文には RSADecryptOAEP を使用してください。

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

### タスクスケジューラ
- インターバル実行
```go
func TodoSomething() {
  fn := func() { ... }
  sail.Schedule("todoSomething", fn).Daily()
}
```
- 時刻に合わせた定期実行
```go
func ScheduleStatistics(run func()) func() {
    return sail.Schedule("statistics", run).AlignToClock().EveryMinute()
}
```

このタスクを 10:03:27 に登録すると、初回の実行予定時刻は 10:04:00 になります。`AlignToClock()` を省略すると 10:04:27 です。実行時刻ちょうどに登録した場合は、次の実行時刻まで待ちます。登録直後にも実行するには `RunOnceImmediately()` を併用します。

- 時刻の調整は固定間隔のタスクにのみ適用されます。`RunAfter` と `RunAt` の動作は変わりません。Unix エポック（UTC）を起点とするため、`Every(7*time.Minute)` は正時をまたいでも 7 分間隔を維持します。`Daily`、`Weekly`、`Monthly`、`Yearly` の間隔はそれぞれ 24 時間、7 日、30 日、365 日です。現地の暦に合わせるには `RunAt` を使います。
- 実行予定時刻を複数回過ぎた場合は、まとめて 1 回だけ実行し、次の予定時刻から通常の周期に戻ります。時計が戻っても、実行済みの時刻に再び起動しないよう、次の予定時刻を維持します。長時間待機する場合は、毎分システム時刻を確認します。
- 時刻の調整に Redis は不要です。各インスタンスが自身の時計を使うため、実際の開始時刻にはずれが生じることがあります。`WithoutOverlapping()` を併用すると同時実行を防げますが、同じ周期内で複数のインスタンスが順に実行することはあります。

- Linux Crontab形式
```go
func TodoSomething() {
  fn := func() { ... }
  sail.Schedule("todoSomething", fn).RunAt("*/5 * * * *")
}
```
- タスクの重複実行を防ぐ
```go
func TodoSomething() {
  fn := func() { ... }
  sail.Schedule("todoSomething", fn).WithoutOverlapping().RunAt("*/5 * * * *")
}
```

リースの喪失を検知するには `sail.ScheduleWithContext` を使います。ロックのオプションは、実行時刻の指定や `RunOnceImmediately()` の呼び出しより前に設定してください。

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

- スケジューラは `sail.SetRedisClient(client).ForSchedule()` で指定したクライアントを使います。未指定の場合はデフォルトの Redis クライアントを使います。重複実行の防止を有効にしないタスクには Redis は不要です。
- `WithoutOverlapping()` と `WithoutOverlappingWithOptions()` はどちらも RedisLockerV2 を使います。ロックが使用中の場合は、待ち行列に入れずにその回の実行をスキップします。排他制御は実行中に限られるため、同じ時間枠内で順に複数回実行されることがあります。
- コールバックの `ctx` をデータベース操作や HTTP リクエストに渡してください。リースを失った場合は `context.Cause(ctx)` で原因を確認できます。従来の `func()` コールバックではリースの喪失を検知できません。重要な書き込みには冪等性の確保やバージョンチェックが必要です。
- 戻り値のキャンセル関数は、以降のスケジュール実行を停止します。実行中のタスクは、処理が終了するかリースを失うまで更新を続けます。コールバックのエラーはログに記録されます。手動呼び出しで `mandatory=true` を指定すると、排他制御を行いません。

### 分散ロック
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

V2 は `sail.SetRedisClient(client).ForRedisLocker()` の設定を引き継ぎます。ロックを取得するたびに固有の所有者トークンが発行されます。どちらの API でもフレームワークが自動でリースを更新します。デフォルトの有効期間は 10 秒で、毎秒まとめて更新します。

コールバック方式では、関数が戻ったときや panic が発生したときにロックの解放を試みます。`TryWithLock` は取得を 1 回だけ試み、ロックが使用中の場合は `sail.ErrLockNotAcquired` を返します。

```go
func WithOrder(ctx context.Context, key string, work func(context.Context) error) error {
    return sail.RedisLockerV2().WithLock(ctx, key, work,
        sail.WithTTL(30*time.Second),
        sail.WithRenewalInterval(5*time.Second),
        sail.WithAcquireTimeout(2*time.Second))
}
```

オプションは `[]sail.LockOption` にまとめられます。エラーの判定には `errors.Is(err, sail.ErrLockNotAcquired)` のように `errors.Is` を使います。ほかに `sail.ErrInvalidLockOptions`、`sail.ErrLockLost`、`sail.ErrLockExpired`、`sail.ErrLockRenewalFailed` があります。正常に解放した後は `lease.Err()` が `sail.ErrLockReleased` を返します。

解放のタイミングを自分で制御するには、`Acquire` または取得を 1 回だけ試みる `TryAcquire` を使います。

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

- `sail.WithAcquireTimeout` はロック取得の待ち時間だけを制限します。親コンテキストは処理全体に適用されます。取得を待つ API は、競合時にデフォルトで 100 ミリ秒ごとに再試行し、Redis のエラーは直ちに返します。
- `sail.WithTTL` には 4 ミリ秒以上の値をミリ秒単位の整数で指定します。デフォルトの更新間隔は 1 秒と TTL/4 のうち短い方です。`sail.WithRenewalInterval` で 1 ミリ秒から TTL/3 までの範囲に設定できます。
- 更新を確認できない場合、所有者が変わった場合、または最後に成功した取得・更新リクエストの送信から TTL の 80% が経過した場合、フレームワークは処理用のコンテキストをキャンセルします。原因は `context.Cause(ctx)` または `lease.Err()` で確認できます。コールバックの終了後にロックが解放されるため、保護対象の処理はすべてコールバック内で完了させてください。
- キャンセルしても確定済みの書き込みは取り消せません。重要な操作では、更新先でバージョンを確認するか、冪等性を確保してください。コールバックが成功しても解放に失敗することがあるため、解放エラーだけを理由に処理を自動で再実行しないでください。

## ドキュメント
[https://go-sail.dev](https://go-sail.dev)  

## ライブデモ  
[https://nav.go-sail.dev](https://nav.go-sail.dev)

## 特徴
- [x] HTTPレスポンダー
    - 統一されたレスポンスフィールド
    - HTTPステータスコード管理
    - ビジネスコード管理
- [x] 様々なコンポーネント
    - データベース
    - メール
    - JWT
    - Kafka
    - ロガー
    - Nacos
    - Etcd
    - Nats
    - Redis
    - Valkey
- [x] サービス登録・発見
    - Nacos
    - Etcd
- [x] ツールキット
    - 暗号化・復号化
    - ファイル操作
    - IP
    - 文字列
    - 乱数
    - 日時
    - ...
- [x] ログ収集・エクスポート
    - ローカルファイル
    - エクスポーター
      - Redis
      - Kafka
      - Nats
- [x] スケジュールタスク
    - キャンセル可能
    - 単発実行
    - 定期実行
    - 時刻に合わせた定期実行
    - Linux Crontab形式
    - タスクの重複実行を防ぐ
- [x] テレメトリ・オブザーバビリティ
  - 呼び出しチェーントレース
  - Prometheus
  - Pprof
  - ログエクスポーター
  - パフォーマンス監視
    - Prometheus
    - Pprof
  - 分散型分位数統計
    - P99
    - P90
    - ...
    - P(N)
- [x] APIエラーコード
  - 動的挿入
  - 多言語対応
- [x] Redisベース分散ロック
  - ブロッキング
  - 非ブロッキング
- [x] APIドキュメント生成
  - Redocly
  - Swagger
- [x] 設定
  - ファイル
  - Etcd
  - Nacos

#### その他プラグイン
[README.md](plugins/README.md)

## ベンチマーク
```shell
ulimit -n 65535 && sh run_benchmark.sh
```  
テスト結果 (実際のHTTPリクエスト)  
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

## 感謝
本プロジェクトを体験、使用中に貴重な提案やコメント、さらに色々なご支援をしてくれた皆様に、心より感謝いたします！
- 設定管理のモジュール最適化提案 [@fujilin](https://github.com/fujilin)
- レスポンダー構文補強最適化提案 [@lichuanzhang](https://github.com/lichuanzhang)
- ロゴ美化 [@ShuaiRen34](https://twitter.com/ShuaiRen34)

## その他
- PR歓迎: [pull request](https://github.com/keepchen/go-sail/compare)
- Issue歓迎: [issue](https://github.com/keepchen/go-sail/issues/new/choose)
- 本プロジェクトが気に入ったら、ぜひStarをお願いします :)

## 導入事例
<table style="text-align: center">
    <thead>
        <tr>
            <td style="border: 1px solid black; padding: 8px;">ロゴ</td>
            <td style="border: 1px solid black; padding: 8px;">URL</td>
            <td style="border: 1px solid black; padding: 8px;">カテゴリ</td>
            <td style="border: 1px solid black; padding: 8px;">業界</td>
        </tr>
    </thead>
    <tbody>
        <tr style="height:200px">
            <td style="border: 1px solid black; padding: 8px;">
              <img src="static/usecases/fsx120-logo.jpg" alt="fsx120.cn" width="200" title="部署の患者記録システム"/>
            </td>
            <td style="border: 1px solid black; padding: 8px;">
                <a href="https://fsx120.cn?ref=go-sail" target="_blank">https://fsx120.cn</a>
            </td>
            <td style="border: 1px solid black; padding: 8px;">
                Webサイト
            </td>
            <td style="border: 1px solid black; padding: 8px;">
                医療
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
                Webサイト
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
                Webサイト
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
                Telegramミニプログラム
            </td>
            <td style="border: 1px solid black; padding: 8px;">
                Web3 GameFi
            </td>
        </tr>
        <tr style="height:200px">
            <td style="border: 1px solid black; padding: 8px;">
              <img src="static/usecases/miniprogram-hpp.png" alt="生活好評助手-小程序" width="200" />
            </td>
            <td style="border: 1px solid black; padding: 8px;">
              -
            </td>
            <td style="border: 1px solid black; padding: 8px;">
                WeChatミニプログラム
            </td>
            <td style="border: 1px solid black; padding: 8px;">
                生活サービス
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
                Webサイト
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
                Webサイト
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
                Webサイト
            </td>
            <td style="border: 1px solid black; padding: 8px;">
                Web3 GameFi
            </td>
        </tr>
    </tbody>
</table>

## スポンサー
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
