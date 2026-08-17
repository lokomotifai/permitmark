<p align="center">
  <a href="https://github.com/lokomotifai/permitmark">
    <img src="assets/brand/permitmark-logo.svg" width="132" height="132" alt="PermitMark">
  </a>
</p>

<h1 align="center">PermitMark</h1>

<p align="center"><strong>Claude Code sırrı kullanır, değeri asla görmez.</strong></p>

<p align="center">
  Claude Code'un onaylı sır kullanımı için yerel yönetişim runtime'ı:<br>
  öntanımlı ret politikası, native anahtarlık üzerinden enjeksiyon,<br>
  eşleşen akış maskelemesi ve her karar için imzalı kanıt kaydı.
</p>

<p align="center">
  <a href="https://github.com/lokomotifai/permitmark/actions/workflows/ci.yml"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/lokomotifai/permitmark/ci.yml?branch=main&amp;style=flat-square&amp;label=CI"></a>
  <a href="https://github.com/lokomotifai/permitmark/releases/tag/v0.1.0-preview.0"><img alt="v0.1.0-preview.0" src="https://img.shields.io/badge/release-v0.1.0--preview.0-D11F26?style=flat-square"></a>
  <a href="https://github.com/lokomotifai/homebrew-tap"><img alt="Homebrew cask" src="https://img.shields.io/badge/brew-lokomotifai%2Ftap%2Fpermitmark-3B3F46?style=flat-square"></a>
  <a href="LICENSE"><img alt="Apache-2.0 lisansı" src="https://img.shields.io/badge/lisans-Apache--2.0-3B3F46?style=flat-square"></a>
</p>

<p align="center">
  <img alt="macOS arm64 teknik önizleme" src="https://img.shields.io/badge/macOS-arm64%20teknik%20önizleme-17191F?style=flat-square">
  <img alt="Apple notarized" src="https://img.shields.io/badge/Apple-notarized-17191F?style=flat-square">
  <img alt="Go 1.26" src="https://img.shields.io/badge/Go-1.26-00ADD8?style=flat-square">
  <img alt="Ağa çıkış yok" src="https://img.shields.io/badge/ağ-çıkış%20yok-3B3F46?style=flat-square">
</p>

<p align="center">
  <a href="#macos-arm64-teknik-önizlemesini-kurun"><strong>Kurulum</strong></a>
  ·
  <a href="#yerel-kanıtı-iki-dakikada-alın"><strong>Yerel kanıt</strong></a>
  ·
  <a href="#kararı-politika-verir"><strong>Politika</strong></a>
  ·
  <a href="docs/threat-model.md"><strong>Tehdit modeli</strong></a>
  ·
  <a href="README.md"><strong>English</strong></a>
</p>

---

> **Yetki hiçbir zaman ajanda değildir.** Claude Code adlandırılmış bir istek
> önerebilir; bir değeri okuyamaz, politikayı genişletemez, kendi komutunu
> onaylayamaz ve kendi çalıştırmasını doğrulanmış ilan edemez.

PermitMark adlandırılmış bir değeri işletim sisteminin anahtarlığında tutar, onu
yalnızca yönetilen bir alt sürecin içinde yerine koyar, dönüş yolundaki eşleşen
veriyi kimse görmeden maskeler ve her politika kararı için imzalı, yerel olarak
doğrulanabilir bir kanıt kaydı yazar. Bir ajanın kimlik bilgisini *kullanmasını*
isteyip, o bilginin prompt'a, transkripte veya log'a hiç girmemesini isteyenler
içindir.

**Durum.** [`v0.1.0-preview.0`](https://github.com/lokomotifai/permitmark/releases/tag/v0.1.0-preview.0)
**macOS arm64 teknik önizlemesi** olarak yayınlandı: Developer ID ile imzalı,
Apple tarafından notarize edilmiş ve kuruma ait bir Homebrew tap'inden
kurulabilir. Kararlı bir sürüm değildir ve hiçbir destek taahhüdü taşımaz.
Bağımsız sızma testi geçici olarak ertelendi ve artakalan riski yalnızca
önizleme için kabul edildi — sentetik ya da kritik olmayan iş yükleriyle kullanın. Bu
cümlenin arkasındaki her kontrol noktası
[yayın hazırlık defterinde](packaging/public-launch-status.json) kayıtlıdır.

## Tek resimde sınır

![PermitMark'ın yönetilen sınırı: Claude Code yer tutucu içeren bir komut önerir, PermitMark politikayı değerlendirir, değeri işletim sistemi anahtarlığından çözer, yönetilen bir alt süreç çalıştırır, dönüş akışını maskeler ve imzalı bir kanıt kaydı ekler](assets/readme/authority-boundary.tr.png)

<p align="center"><sub><a href="assets/readme/authority-boundary.tr.svg">SVG kaynağını görüntüleyin</a></sub></p>

| Soru                                         | PermitMark'ın yanıtı                                                                                                                     |
| -------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------ |
| Claude Code ne görür?                        | Karardan önce bir `{{pm:NAME}}` yer tutucusu, karardan sonra sır içermeyen bir çalıştırma bileti. Hook yanıtı hiçbir zaman değer taşımaz.  |
| Değer nerede durur?                          | Yalnızca native işletim sistemi anahtarlığında. Gizli standart girdiyle alınır, hiçbir zaman komut argümanıyla değil.                     |
| Kararı kim verir?                            | Yerel katı YAML politikası: öntanımlı ret, sıralı komut glob'ları, kural başına sır adı listesi ve tek bir `allow`, `ask` ya da `deny`.   |
| Alt süreç sırrı yazdırırsa?                  | Alt sürecin stdout ve stderr çıktısı PermitMark yaymadan önce taranır; o çalıştırmada kullanılan değerlerin ham ve belirtilen base64 biçimleri değiştirilir. |
| Sonrasında geriye ne kalır?                  | Karar başına bir imzalı, hash ile zincirlenmiş kanıt kaydı — sır adı, kural, karar, zaman damgası, önceki kaydın hash'i; asla değerin kendisi değil. |
| Makineden ne çıkar?                          | Hiçbir şey. Telemetri, güncelleme kontrolü, çökme raporu ya da uzak arama yok. Dashboard `127.0.0.1` üzerinde salt-okunur bir dinleyicidir. |

## macOS arm64 teknik önizlemesini kurun

    brew install --cask lokomotifai/tap/permitmark
    permitmark --version

Cask, yayınlanan arşivin tam SHA-256 değerini sabitler; kurulan ikili dosya
bağımsız nitelemeden geçen notarize edilmiş baytların aynısıdır. İlk kullanımdan
önce
[sürüm notlarını](https://github.com/lokomotifai/permitmark/releases/tag/v0.1.0-preview.0)
okuyun.

Kaldırmak için:

    brew uninstall --cask permitmark

Bu önizleme Windows, Linux ve macOS amd64 ikili dosyalarını dağıtmaz.

## Yerel kanıtı iki dakikada alın

Bu yürüyüş mevcut kaynak ağacını derler ve yalnızca üretilmiş sentetik bir değer
kullanır; gerçek bir kimlik bilgisi işin içine girmez. macOS'ta baştan sona aynı
derlenmiş ikiliyi kullanın: kaynaktan yapılan derlemeler ad-hoc'tur ve farklı bir
Keychain kimliğine sahip olabilir; tam Developer ID akışı
[docs/signing.md](docs/signing.md) içindedir. Linux, erişilebilir ve kilidi açık
bir Secret Service koleksiyonu ister. Windows yalnızca önizlemedir ve Claude
yönetişimi Git Bash ile sınırlıdır.

Depo kökünden:

    go build -trimpath -o ./permitmark ./cmd/permitmark
    mkdir -p .permitmark
    cp .permitmark/policy.example.yaml .permitmark/policy.yaml
    ./permitmark init
    fixture=$(scripts/generate-synthetic-fixture.sh readme-quickstart)
    printf '%s\n' "$fixture" | ./permitmark set EXAMPLE_API_KEY
    ./permitmark run -- printf '%s\n' '{{pm:EXAMPLE_API_KEY}}'
    ./permitmark verify
    ./permitmark verify --json
    ./permitmark dashboard
    ./permitmark init

Yönetilen `printf`, üretilen değeri değil `[PERMITMARK_REDACTED:EXAMPLE_API_KEY]`
yazdırır. `init` komutunu tekrarlamak bayt düzeyinde etkisizdir ve ilgisiz Claude
ayarları ile `CLAUDE.md` içeriğini korur. `set` hiçbir zaman konumsal bir değer
kabul etmez; stdin bir terminal olduğunda girdi yankısı kapatılır ve her dönüşte
geri açılır.

### Komut yüzeyi

    permitmark --help
    permitmark --version
    permitmark init [--policy PATH] [--claude-scope project|local|user]
    permitmark set NAME
    permitmark run [--policy PATH] [--scan-high-entropy] [--agent AGENT] [--task TASK] -- COMMAND [ARG...]
    permitmark verify [--json]
    permitmark dashboard [--port PORT] [--open]

Yönetilen bir değeri yazdıran ya da dışa aktaran bir komut bilinçli olarak
yoktur. Hook, executor ve broker alt komutları entegrasyon yüzeyidir ve kısa
genel yardımın dışında tutulur.

`dashboard`, kullanıcı başına çalışan mevcut broker'dan gömülü salt-okunur
arayüzü `127.0.0.1:3219` üzerinde başlatmasını ister, yerel URL'yi ve hazır olma
durumunu yazdırır, sonra çıkar; broker hizmet vermeye devam eder. Başka bir yerel
port için `--port PORT` kullanın; farklı bir port ya da proje, zaten çalışan bir
dashboard ile çakışır, bu yüzden bu ayarları değiştirmeden önce broker'ı yeniden
başlatın. Tarayıcı yalnızca `--open` açıkça verildiğinde açılır.

Dashboard'un uzak kaynağı, formu, düzenleyicisi veya yazma yöntemi yoktur.
Yalnızca tiplenmiş hazır olma durumunu, etkin politika yolunu/digest'ini/öntanımını
ve kural kimliklerini, kararları ve sır adlarını, sınırlı sayıda güncel kanıt
kararını ve zincir bütünlüğünü gösterir. Komutları, yönetilen değerleri, çıktıyı,
ortam değişkenlerini, politika gerekçelerini, transkript yollarını, imza
materyalini veya ham arka uç hatalarını asla döndürmez.

## Kararı politika verir

![PermitMark karar akışı: adlandırılmış istek ilk eşleşen politika kuralına göre değerlendirilir ve allow, ask ya da deny sonucunu verir; her sonuç hash ile zincirlenmiş kanıta tek bir imzalı kayıt ekler](assets/readme/decision-lifecycle.tr.png)

<p align="center"><sub><a href="assets/readme/decision-lifecycle.tr.svg">SVG kaynağını görüntüleyin</a></sub></p>

Depoda yalnızca sahte bir sır adı içeren, öntanımlı ret örneği olan
[.permitmark/policy.example.yaml](.permitmark/policy.example.yaml) bulunur:

    version: 1
    default: deny
    rules:
      - id: local-redaction-proof
        command: 'printf *{{pm:EXAMPLE_API_KEY}}*'
        secrets:
          - EXAMPLE_API_KEY
        decision: allow
        reason: Prove local injection and return-path redaction with synthetic data.

Politika motoru bu şemayı katı biçimde ayrıştırır. Kök yalnızca `version`,
`default` ve sıralı `rules` içerir; sürüm tam olarak 1, öntanım tam olarak `deny`
olmalıdır. Her kuralın benzersiz küçük harfli bir kimliği, 1–4.096 baytlık
sabitlenmiş bir glob'u, 1–64 benzersiz kanonik sır adı, tek bir
`allow`/`ask`/`deny` kararı ve yazdırılabilir 1–256 karakterlik bir gerekçesi
vardır. Bir kural, ancak eşleşen ilk komut glob'u ise **ve** listesi istenen her
adı içeriyorsa yetki verir.

Glob eşleşmesi geçerli UTF-8 üzerinde bayt yönelimlidir: `*` herhangi bir bayt
dizisiyle, `?` tek baytla eşleşir; ters bölü yalnızca `*`, `?` ve ters bölü
karakterlerini kaçış olarak alır. Düzenli ifade, karakter sınıfı, uzak include, merge key, alias veya ek
YAML belgesi yoktur. Bilinmeyen alanlar, yinelenen anahtarlar, güvensiz kabuk
konumları ve bozuk girdi kapalı biçimde başarısız olur. Doğrudan `run --`,
argüman içi ikameden sonra özgün argüman vektörünü kullanır; deterministik
işlenmiş biçim yalnızca politika eşleşmesi ve yer tutucu doğrulaması için
kullanılır.

Örnek politika bilinçli olarak dar ve sentetiktir. Ad eklemeden önce gerçek bir
politikayı gözden geçirin, `default: deny` ayarını koruyun ve `ask` kararının
güvenilir Claude izin arayüzünü gerektirdiğini unutmayın — etkileşimsiz doğrudan
bir `run`, `ask` kararını onay saymaz.

## PermitMark neyi korur, neyi koruyamaz

Korumanın birimi tek bir yönetilen sır erişimidir:

    adlandırılmış istek -> politika kararı -> aracılı enjeksiyon ya da ret
        -> eşleşen akış maskelemesi -> imzalı kanıt -> doğrulama

PermitMark, açıkça yönetilen bir komut sırasında kazara ya da ajan aracılı ifşayı
azaltır. Şunlara karşı **korumaz**:

- kötü niyetli bir geliştirici, root ya da yönetici, veya aynı kullanıcıyla çalışan
  düşmanca bir süreç;
- ele geçirilmiş bir işletim sistemi, keylogger, hata ayıklayıcı, bellek okuyucu
  ya da native anahtarlık uygulaması;
- politika bir programa değeri almasına açıkça izin verdikten sonra o değeri
  kasıtlı olarak kötüye kullanan alt program;
- kaynak dosyalar, prompt'lar, ortam değişkenleri, pano içeriği, kabuk geçmişi ya
  da PermitMark dışındaki herhangi bir yol üzerinden giren sırlar;
- olası her dönüşüm, kodlama ya da genel DLP problemi;
- PermitMark sürecinin dışındaki Claude Code telemetri veya analitik yapılandırması.

Tam normatif sınır [docs/threat-model.md](docs/threat-model.md) içindedir. Orada
listelenen bir istisna güvenlik açığı değildir — yönetilen erişim sınırının
*içindeki* beklenmedik bir başarısızlık açıktır ve [SECURITY.md](SECURITY.md)
kapsamına girer.

## Platform sözleşmesi

Derleme matrisi macOS amd64/arm64, Linux amd64/arm64 ve Windows amd64'tür. Yalnızca
macOS arm64 dağıtılır ve hiçbir hedef kararlı ya da genel destekli olarak
etiketlenmemiştir.

| Hedef         | Dağıtım                                | Native gözlem                                                                                    | Etiket                                     |
| ------------- | -------------------------------------- | -------------------------------------------------------------------------------------------------- | ------------------------------------------ |
| macOS arm64   | Yayınlanmış ön sürüm + Homebrew cask   | Developer ID imzalı, Apple notarize; bağımsız notarize WP-11/WP-13 ve sentetik WP-12 geçti          | Teknik önizleme; kararlı destek değil      |
| macOS amd64   | Dağıtılmıyor                           | Native amd64 üzerinde yapılmadı                                                                    | Desteklenmeyen çapraz derleme önizlemesi   |
| Linux amd64   | Dağıtılmıyor                           | GNOME/alternatif Secret Service gözlenmedi                                                          | Desteklenmeyen çapraz derleme önizlemesi   |
| Linux arm64   | Dağıtılmıyor                           | GNOME/alternatif Secret Service gözlenmedi                                                          | Desteklenmeyen çapraz derleme önizlemesi   |
| Windows amd64 | Dağıtılmıyor                           | Git Bash/adlandırılmış pipe/Credential Manager gözlenmedi                                           | Desteklenmeyen çapraz derleme önizlemesi   |

macOS kararlı bir kod imzalama kimliği gerektirir; `/usr/bin/security` üzerinden CLI
geri dönüşü yasaktır. Linux, kullanıcı D-Bus oturumunda erişilebilir ve kilidi açık
bir freedesktop Secret Service sağlayıcısı ister ve başsız dosya geri dönüşü yoktur.
Windows yalnızca Git Bash sözdizimini yönetir; native PowerShell yönetişimi ve
Windows arm64 v1 dışındadır.

Anahtarlık katmanı yalnızca `github.com/lexfrei/keychain` kütüphanesinin sessiz
native varsayılanını kullanır. Dosya, ortam değişkeni, pano, uzak ya da komut satırı
geri dönüşü yoktur; özel anahtar veya yönetilen değer dışa aktarımı sunmaz. Servis
adı `ai.lokomotif.permitmark`; yönetilen hesaplar `secret/NAME` biçimindedir, imza
tohumları ve sır içermeyen çapalar zincire özgü hesaplar kullanır. Yerel katalog
yalnızca sıralı adları ve UTC son-yazma zaman damgalarını içerir — PermitMark
anahtarlığı asla listelemez.

macOS'ta kararlı bir Apple Team ID'si olmayan geliştirme ikilileri, native Keychain
erişimi kod kimliğine bağlı olduğu için yeniden derlemeden sonra sessiz erişimi
kaybedebilir. Windows'ta Credential Manager geçerli kullanıcı kapsamlıdır ve
PermitMark durum ACL'leri yalnızca o kullanıcıya ve SYSTEM'e izin verir.

## Kaynaktan derleme ve doğrulama

Dil tabanı Go 1.26.4'tür; yerel doğrulama şu an Go 1.26.5 kullanır. Politika motoru
Bash AST doğrulaması için `mvdan.cc/sh/v3` 3.13.1'i, katı çözümleme için
`go.yaml.in/yaml/v3` 3.0.5'i sabitler. Komutlar `GOTOOLCHAIN=local` ve `GOPROXY=off`
kullanır; böylece [docs/development.md](docs/development.md) içindeki ayrıca
yetkilendirilmiş bootstrap dışında doğrulama hiçbir zaman toolchain ya da modül
indirmez.

Gerekli araçlar kuruluyken:

    make verify-change
    make gate-wp00
    make test-hook-contract-offline NETWORK=disabled
    make verify-nightly
    make gate-release-candidate
    make check-public-launch-readiness

`make gate-wp00`; araç sürümlerini, komut çıkış kodlarını, lisans girdilerini,
cgo'suz ikili digest'ini ve nihai sonucu `artifacts/gates/WP-00/` altında kaydeder.
Derleme ve gate çıktıları yereldir ve Git tarafından yok sayılır. İmzalama,
notarizasyon ve sürüm adayı gate'leri [docs/signing.md](docs/signing.md) içindeki
tam onaylı değerleri ve önkoşulları gerektirir; aynı notarize adayın bağımsız
verdiktleri ve tam paket manifesti olmadan kapalı biçimde başarısız kalır.

Kurtarma: önce `./permitmark verify` çalıştırın, ardından `./permitmark init`
komutunu yalnızca doğrulama başarılıysa ya da belgelenmiş geriden gelen çapa
kurtarması geçerliyse tekrarlayın. Kanıt satırlarını asla düzenlemeyin, bozuk bir
kuyruğu silmeyin ve mevcut bir zincirin imza kimliğini değiştirmeyin. `evidence.db`
dosyasını, WAL/SHM eşlerini ve native Keychain çapasını tek bir yedek birimi olarak
görün; bkz. [docs/operations.md](docs/operations.md).

## Sürüm bütünlüğü

- Yayınlanan arşiv, güvenli zaman damgasıyla Developer ID imzalıdır ve dağıtılan
  baytların tam olarak aynısı Apple'ın notarizasyon servisince kabul edilmiştir.
- Homebrew cask'i bu arşivin SHA-256 değerini sabitler; temiz kullanıcı kurulumu
  aynı ikili digest'ini üretir.
- Bağımsız doğrulayıcılar aynı baytlar üzerinde sürüm değişmezlerini, temiz
  kullanıcı kurulumunu ve gigabaytlarca ham/dört Base64 biçimli sızıntı taramasını
  yeniden çalıştırdı.
- Snapshot arşivleri yanlarında SHA-256 sağlamaları, SPDX SBOM'ları ve yerel
  provenance beyanları taşır; bkz. [CHECKSUMS.md](CHECKSUMS.md).
- Kaynak deposunda zorunlu inceleme, doğrusal geçmiş, push korumalı gizli tarama,
  Dependabot güvenlik güncellemeleri ve genişletilmiş sorgu setiyle CodeQL açık
  uyarı olmadan çalışır.

Sağlamalar ve notarizasyon, bir yapıtın nereden geldiğini ve değişmediğini kanıtlar.
Davranışını sertifikalandırmaz; ertelenen sızma testi hâlâ ertelenmiş durumdadır.

## Proje durumu ve topluluk

PermitMark kurucu liderliğinde yürür ve bu teknik önizleme boyunca **dış katkılara
kapalıdır**. Pull request'ler birleştirilmez ve kopyalanmaz. Sentetik, güvenlikle
ilgisiz bir hata için genel bir issue açabilirsiniz; şüpheli açıklar ise GitHub'ın
özel açık bildirim akışına aittir — bu akış sentetik bir raporla uçtan uca test
edilmiştir.

| Belge                                                        | Projeyi neye bağlar                                                                            |
| ------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ |
| [Güvenlik](SECURITY.md)                                      | Özel bildirim rotası, koordineli ele alma adımları ve bir önizlemenin ifşa sınırları.           |
| [Destek](SUPPORT.md)                                         | Her ihtiyaç için doğru rota ve önizleme desteğinin sınırı.                                       |
| [Katkı](CONTRIBUTING.md)                                     | Dış katkıların neden kapalı olduğu ve açılmadan önce nelerin yayımlanması gerektiği.            |
| [Yönetişim](GOVERNANCE.md)                                   | Kimin karar verdiği, hangi kararların ürün sahibi onayı gerektirdiği ve neyin bunu değiştireceği.|
| [Bakımcılar](MAINTAINERS.md)                                 | Adı geçen bakımcı, kapsamı, hassas yetkileri ve doğrulanmış iletişim rotaları.                   |
| [Davranış kuralları](CODE_OF_CONDUCT.md)                     | Katılım standartları, özel bildirim ve orantılı yanıt basamakları.                              |
| [Yol haritası](ROADMAP.md)                                   | Yön ve PermitMark'ın bilinçli olarak vaat etmediği yetenekler.                                   |
| [Değişiklik günlüğü](CHANGELOG.md)                           | Yayınlanan önizlemenin içeriği ve `main` üzerinde hâlâ yayınlanmamış olanlar.                    |
| [Ad ve logo politikası](TRADEMARKS.md)                       | Onay ya da resmiyet imasına girmeden olgusal, tanımlayıcı kullanım.                             |
| [Yayın defteri](packaging/public-launch-status.json)         | Her sürüm kontrol noktasının ve kanıt digest'inin makine okunabilir kaydı.                       |

Mimari, operasyon, üst akış hook sözleşmesi ve tedarikçiden bağımsız güvenlik
inceleme kapsamı [docs/](docs/) altındadır:
[architecture.md](docs/architecture.md), [operations.md](docs/operations.md),
[hook-contract.md](docs/hook-contract.md),
[public-release.md](docs/public-release.md) ve
[pentest-scope.md](docs/pentest-scope.md).

## Dil, lisans ve ad

Kod, CLI metni, dashboard metni ve kanonik dokümantasyon v1'de İngilizcedir. Bu
README'nin [İngilizce sürümü](README.md) kanonik metindir; bu çeviri bilgilendirme
amaçlıdır ve fark hâlinde İngilizce metin geçerlidir.

Kod Apache License 2.0 ile lisanslıdır; bkz. [LICENSE](LICENSE) ve [NOTICE](NOTICE).
Lisans, PermitMark adını veya logosunu bir ürün kimliği olarak kullanma hakkı
vermez — bkz. [TRADEMARKS.md](TRADEMARKS.md) ve [assets/brand/](assets/brand/).
[CLA.md](CLA.md) onaylanmış kapalı katkı hukuki durumunu kaydeder.

---

<p align="center"><strong>Sırrı adlandırın. Kararı yerelde verin. Dönüş yolunu maskeleyin. Kanıtı saklayın.</strong></p>
