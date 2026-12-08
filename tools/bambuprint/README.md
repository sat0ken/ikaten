# bambuprint

Bambu Lab のプリンタ(A1 mini を想定)へ、Bambu Studio を開かずにコマンドでファイルを送って印刷するツールです。同じ LAN 内のプリンタに直接つなぎ、クラウドは使いません。

通信の手順は [bambuddy](https://github.com/maziggy/bambuddy) の実装を参考にしました(コードは流用せず、Go で書き直しています)。

1. MQTT(8883番、TLS)でプリンタの状態を確認する。印刷中なら何も送らずに止める
2. FTPS(990番)で SD カードの直下にファイルを送る
3. MQTT で `project_file` コマンドを送り、印刷を始める

## 準備

### プリンタ側

1. 設定 → ネットワーク → **LAN Only Mode** をオン
2. **Developer Mode(開発者モード)** をオン(LAN Only Mode をオンにすると出てきます)
3. 同じ画面の **アクセスコード**(8桁)と **IPアドレス** を控える
4. SD カードを入れておく

開発者モードがオフだと、状態は読めても印刷の指示が通りません。オンにするとクラウド経由の機能(Bambu Handy など)は使えなくなります。

### 印刷するファイル

プリンタは 3MF の中の `Metadata/plate_N.gcode` を印刷するので、**スライス済み**の 3MF が必要です。Bambu Studio でスライスしたあと、「ファイル → エクスポート → スライス済みプレートファイルをエクスポート」で `.gcode.3mf` を保存してください。スライスしていない 3MF や STL を渡すとエラーで止まります。

### インストール

Go 1.24 以上が必要です。

```sh
cd tools/bambuprint
go install .
```

`$(go env GOPATH)/bin/bambuprint` ができます。

### 設定ファイル(YAML)

接続先と、`print` のオプションの既定値を YAML で書いておけます。置き場所は OS によって変わり、`bambuprint` を引数なしで実行すると表示されます(Linux: `~/.config/bambuprint/config.yaml`、macOS: `~/Library/Application Support/bambuprint/config.yaml`、Windows: `%AppData%\bambuprint\config.yaml`)。全項目の説明付きの例が [config.example.yaml](config.example.yaml) にあります。

```yaml
host: 192.168.1.50
access_code: "12345678"
serial: ""

print:
  plate: 1
  ams: [0, 2]        # AMS lite のスロット。外部スプールなら書かないか []
  bed_level: auto
  timelapse: false
  wait: true
```

- `serial` は空のままでかまいません。プリンタが TLS で示す証明書から読み取ります。読み取れない場合は、プリンタの画面(設定 → デバイス)に出るシリアル番号を書いてください。
- `print:` の値はコマンドラインのオプションの既定値になります。**コマンドラインで指定した値が優先**です(例: 設定ファイルが `ams: [0, 2]` でも `-ams none` で外部スプール、`-plate 2` で2枚目)。
- `ams` は `[0, 2]` のほかに `0,2` や `none` とも書けます。
- 書き間違えたキー(`palte` など)や不正な値はエラーで知らせます。
- `-config FILE` で別の設定ファイルを使えます。フィラメントの割り当てが決まっている作品ごとに用意しておく、といった使い方もできます。

```bash
bambuprint print -config ~/bambu/two-color.yaml keychain.gcode.3mf
```

接続先は環境変数 `BAMBU_HOST` / `BAMBU_ACCESS_CODE` / `BAMBU_SERIAL` や、`-host` / `-code` / `-serial` でも指定できます(フラグ → 環境変数 → 設定ファイルの順に優先)。アクセスコードを `-code` で渡すとシェルの履歴に残るので注意してください。`access_code` は引用符で囲んでおくと確実です。

## 使い方

```sh
bambuprint print benchy.gcode.3mf            # 送って印刷開始
bambuprint print benchy.gcode.3mf -wait      # 終わるまで進捗を表示(Ctrl+C で表示だけ終了)
bambuprint print box.gcode.3mf -plate 2      # 2枚目のプレートを印刷
bambuprint upload benchy.gcode.3mf           # SD カードへ送るだけ
bambuprint status                            # 状態を表示
bambuprint status -wait                      # 印刷中なら終わるまで進捗を表示
bambuprint pause / resume / stop             # 一時停止・再開・中止
```

### print のオプション

| オプション | 既定値 | 内容 |
|---|---|---|
| `-plate N` | 1 | 印刷するプレート番号 |
| `-ams 0,2` | なし | AMS lite を使う。3MF のフィラメント順に、使うスロット(0〜3)をカンマ区切りで。`-1` は使わない、`254` は外部スプール。なし(`none`)なら外部スプールで印刷 |
| `-bed-level` | auto | ベッドレベリング `auto` / `on` / `off` |
| `-flow-cali` | auto | 流量キャリブレーション `auto` / `on` / `off` |
| `-vibration-cali` | true | 振動補正。省くときは `-vibration-cali=false` |
| `-timelapse` | false | タイムラプスを撮る |
| `-name` | 元の名前 | SD カード上のファイル名 |
| `-ftp-data` | auto | FTP のデータ通路。下を参照 |
| `-wait` | false | 終わるまで進捗を表示 |
| `-timeout` | 30s | 通信のタイムアウト |
| `-config` | 上記の場所 | 設定ファイル |

「既定値」は設定ファイルに書かなかったときの値です。`-name`、`-timeout`、`-config` 以外は設定ファイルの `print:` に書けます(キー名は `bed_level` のようにハイフンをアンダースコアにしたもの)。

オプションはファイル名の前でも後ろでもかまいません。

## A1 / A1 mini の FTP について

Bambu のプリンタは、FTP のデータ通路も TLS で暗号化して送るのが基本です。ところが A1 / A1 mini はファームウェアによって、暗号化したデータ通路で止まったり失敗したりし、暗号化しない通路(PROT C)なら通ることがあります(bambuddy でも同じ対処をしています)。

`-ftp-data auto`(既定)では TLS → 平文の順に試し、うまくいった方式をプリンタごとに覚えて、次からはそれを先に使います。決め打ちしたいときは `-ftp-data tls` か `-ftp-data clear` を指定してください。平文でもログイン(制御通路)は TLS のままで、アクセスコードは暗号化されます。

## 注意

- 印刷中・一時停止中・準備中のプリンタには送りません。A1 mini は使用中に印刷指示を受けると、実行中の印刷が中止されることがあるためです。
- 同じ名前のファイルが SD カードにあれば上書きされます。
- プリンタの証明書は検証していません(Bambu の独自 CA で発行され、IP アドレスでは検証できないため。Bambu Studio や bambuddy も同様)。信頼できる LAN 内で使ってください。

## テスト

実機がなくても、テストの中で偽のプリンタ(FTPS サーバと MQTT ブローカー)を立てて、アップロードから印刷開始・完了までを確認します。

```sh
go test ./...
```
