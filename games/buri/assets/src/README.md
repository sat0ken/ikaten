# ブリと波の絵について

このディレクトリの画像と、これをもとに `../gen.go` で作った画像(`../*.png`、`../*.ika`)は、[BuriKaigi 2027 のプレスキット](https://burikaigi.dev/presskit/)の絵を使っています。

© BuriKaigi 実行委員会

ikaten の MIT License と Apache License 2.0 の対象外です。プレスキットの利用条件は次のとおりです(2026年12月時点のページから引用)。

> BuriKaigi 2027 を盛り上げるための宣伝や告知などに、ご自由にご利用ください。
>
> グッズやプレスリリースにもご利用いただけます。その際は、BuriKaigi 2027 の公式グッズや公式プレスリリースと誤認されないよう、ご配慮をお願いいたします。
>
> 不適切な利用であると運営が判断した場合は、利用・掲載の取り下げをお願いすることがあります。

このゲーム(`games/buri`)と、同じ画像を使う `games/burippy`、`games/burinet` は、BuriKaigi 2027 を盛り上げるために作ったファンメイドのゲームで、BuriKaigi 実行委員会の公式のものではありません。運営から取り下げを求められた場合は、これらの画像とゲームを取り除きます。

## 元の画像と加工

| ファイル | 元の画像(プレスキット rev1 の ZIP) | 加工 |
| --- | --- | --- |
| `buri2.png` | `BuriKaigi2027カラーブリ2_白フチ.png`(1291×1562) | 透明な余白を切り取り、高さ320に縮小 |
| `wave1.png` | `BuriKaigi2027カラー波1_白フチ.png`(3944×1968) | 透明な余白を切り取り、幅800に縮小 |
| `wave2.png` | `BuriKaigi2027カラー波2_白フチ.png`(3937×969) | 透明な余白を切り取り、幅960に縮小 |

`../gen.go` はこれらから次の画像を作ります。

- `buri.png`: ブリを6通りに回して縮小し、まわりのしぶきを除き、プレスキットの3色(白、青、黄)だけで描いたもの。縁を白にしています
- `title.png`: ブリ2をしぶきごと高さ80に縮小し、3色だけで描いたもの
- `beachnear.png`、`stormnear.png`: 波2を幅240に縮小し、海の色の上に重ねて、ブリが前に見えるよう海の色に寄せて薄めたもの。下端の白い縁は海の色で塗りつぶしています
- `stormfar.png`: 波1の左右と下の白い縁を切り、高さ72に縮小して、空のグラデーションの上に重ね、空の色に寄せて薄めたもの

`beachfar.png`(立山連峰)と `deepfar.png`(岩と海藻)はプレスキットを使わず、`../gen.go` がコードで描いたもので、MIT License です。

`games/burippy` は、このうち `buri.png`、`title.png`、`beachfar.png`、`beachnear.png` を `go generate` で `games/burippy/assets/` のIKA1形式に変換して使います。

`games/burinet` は、`title.png` だけを `go generate` で `games/burinet/assets/` のIKA1形式に変換し、タイトルに使います。
