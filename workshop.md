# Workshop akışı

Eğitmen notu. Bu dosya `.gitignore`'da durur, repoya girmez.

Her blokta üç şey var: **Yap** (komutlar), **Anlat** (söyleyeceğin), **Kontrol** (bakacağın).

| Saat | Blok | Süre |
| --- | --- | --- |
| 0:00 | Açılış ve Blok 1: zihinsel model | 15 dk |
| 0:15 | Blok 2: değiştir, incele, commit'le | 15 dk |
| 0:30 | Blok 3: branch, merge, conflict | 15 dk |
| 0:45 | Blok 4: GitHub ve pull request | 15 dk |
| 1:00 | Mola | 15 dk |
| 1:15 | Blok 5: ajanla git | 25 dk |
| 1:40 | Blok 6: CI | 15 dk |
| 1:55 | Blok 7: pipeline'da ajan | 15 dk |
| 2:10 | Kapanış | 5 dk |

## Workshop'tan önce (bir kez)

1. CI dosyasını yerine taşı. Dosya `.gitignore`'da olduğu için repoya girmez:

```bash
mkdir -p .github/workflows
mv ci.yml .github/workflows/ci.yml
```

2. GitHub'da `workshop` adında boş bir repo aç. "Add a README" işaretli olmasın.
3. Klasörü git'e ve GitHub'a bağla, ilk commit'i at:

```bash
git init -b main
git remote add origin https://github.com/erenkaratas99/workshop.git
git add .gitignore go.mod main.go
git status
git commit -m "İlk commit"
git push -u origin main
```

`git status` yalnızca bu üç dosyayı göstermeli. `workshop.md` ve `ci.yml` görünmemeli.

4. [Claude GitHub uygulamasını](https://github.com/apps/claude) `workshop` reposuna kur.
5. Console'daki federation kuralının subject'ini bu repoya çevir. Önce reponun numarasını al:

```bash
gh api repos/erenkaratas99/workshop --jq .id
```

Subject şu olacak (sondaki sayı yerine çıkan numarayı yaz):

```text
repo:erenkaratas99@77201153/workshop@REPO_NUMARASI:*
```

Repoyu silip yeniden açarsan numara değişir; 4. ve 5. adımı yeniden yap.

6. Kontrol listesi:

- [ ] `gh auth status` girişli gösteriyor.
- [ ] `go run .` ekrana `eren` yazıyor.
- [ ] Console'daki workspace'te kredi var.
- [ ] GoLand'de yazı boyutu salondan okunacak kadar büyük.

## Açılış ve Blok 1: zihinsel model (0:00, 15 dk)

**Yap**

```bash
go run .
git log --oneline
git status
```

**Anlat**

- Hedef: "İki saat sonra bir pull request'in merge edildiğini, CI'ın yeşile döndüğünü ve bir AI ajanın yazdığı kodu nasıl inceleyeceğinizi görmüş olacaksınız."
- `go run .`: "Projemiz bu kadar: tek dosya, tek satır. Bilerek basit, çünkü bugün konumuz Go değil git."
- "Git projenizin fotoğraf albümü. Her commit, projenin o anki hâlinin fotoğrafı. Bir şeyi bozarsanız eski fotoğrafa dönersiniz."
- `git log --oneline`: "Albüme böyle bakılır. Şimdilik içinde tek fotoğraf var."
- `git status`: "Bugün en çok yazacağınız komut. Sorduğu soru: neredeyim, ne değişti? Şu an temiz."

**Kontrol**

- `git status` çıktısında `nothing to commit, working tree clean` yazıyor.

## Blok 2: değiştir, incele, commit'le (0:15, 15 dk)

**Yap**

1. `main.go`'da `"eren"` yerine `"jordan"` yaz, kaydet.

```bash
go run .
git status
git diff
git add main.go
git diff --staged
git commit -m "Adımı yaz"
git log --oneline
```

2. Boz: `main.go`'nun en sonundaki `}` karakterini sil, kaydet.

```bash
go run .
git diff
git restore main.go
go run .
```

**Anlat**

- Açılış cümlesi: "Git'te her iş aynı döngü: değiştir, bak, seç, kaydet."
- `git status`: "Git fark etti: `main.go` değişmiş. Ama bu değişiklik henüz albümde değil."
- `git diff`: "Kırmızı eski satır, yeşil yeni satır. Commit'ten önce diff okumak bugünün en önemli alışkanlığı."
- `git add`: "Bir sonraki fotoğrafa neyin gireceğini seçiyorum. Bu bekleme alanının adı staging."
- `git commit`: "Deklanşöre bastım. Mesaj, fotoğrafın arkasına yazılan not."
- `git restore`: "Dosya son fotoğraftaki hâline döndü. Dikkat: geri aldığınız değişiklik kaybolur."

**Kontrol**

- `git log --oneline` en üstte `Adımı yaz` satırını gösteriyor.
- Son `go run .` ekrana `jordan` yazıyor.

## Blok 3: branch, merge, conflict (0:30, 15 dk)

**Yap**

1. Yeni branch:

```bash
git switch -c soyad
```

2. Satırı `fmt.Println("michael jordan")` yap, kaydet.

```bash
git add main.go
git commit -m "Soyadı ekle"
git switch main
```

3. Dosya yine `"jordan"` diyor. Bu kez `fmt.Println("merhaba jordan")` yap, kaydet.

```bash
git add main.go
git commit -m "Selam ekle"
git merge soyad
```

4. Conflict çıkar. İşaretli beş satırı sil, yerine şunu yaz, kaydet: `fmt.Println("merhaba michael jordan")`. GoLand "Resolve conflicts" penceresi önerirse kapat.

```bash
go run .
git add main.go
git commit --no-edit
git log --oneline --graph --all
git branch -d soyad
```

**Anlat**

- Açılış cümlesi: "Branch, albümde bir fotoğrafı gösteren etikettir. Yeni dalda denersiniz; beğenirseniz birleştirir, beğenmezseniz silersiniz."
- `git switch main` sonrası: "Dosya eski hâline döndü. Değişiklik kaybolmadı, öbür dalda duruyor."
- `git merge`: "Git bu ikisini kendisi birleştiremiyor. Bu bir hata değil; 'hangisi doğru, sen karar ver' diyor."
- İşaretler: "Üstteki benim durduğum dal, alttaki gelen dal. Birini seçmek zorunda değilsiniz; burada ikisini birleştiriyoruz."
- `go run .`: "Commit'ten önce çalıştırıyorum. İşaret kaldıysa program derlenmez."
- Grafik: "İki kol ayrılıp yeniden birleşiyor. Birleştiği nokta merge commit'i."

Salonda en çok takılınan yer: commit atmadan dal değiştirilirse değişiklik de birlikte taşınır.

**Kontrol**

- `go run .` ekrana `merhaba michael jordan` yazıyor.
- Grafikte iki kolun birleştiği bir merge commit'i var.

## Blok 4: GitHub ve pull request (0:45, 15 dk)

**Yap**

1. Commit'leri gönder, yeni branch aç:

```bash
git push
git switch -c selam
```

2. `main.go`'da ilk satırın altına ikinci bir satır ekle, kaydet: `fmt.Println("istinye")`

```bash
go run .
git add main.go
git commit -m "İkinci satırı ekle"
git push -u origin selam
gh pr create --fill
gh pr view --web
```

3. Tarayıcıda **Files changed** sekmesini göster. Sonra **Merge pull request → Confirm merge → Delete branch**.

```bash
git switch main
git pull
git branch -d selam
```

**Anlat**

- `git push -u origin selam`: "Dalımı GitHub'a gönderiyorum. `origin`, GitHub'daki reponun takma adı. `-u` iki dalı birbirine bağlar."
- Pull request: "'Değişikliğimi `main`'e almak istiyorum, önce bir bakın' demenin yolu. GitLab'da adı merge request."
- "Neden doğrudan `main`'e push etmiyoruz? `main` herkesin ortak hâli. Oraya giren her değişikliği önce bir çift göz görsün."
- **Files changed**: "Ekip arkadaşınız kodunuzu burada okur. İkinci saatte ajanın yazdığı kodu da burada inceleyeceğiz."
- `git pull`: "Merge GitHub'da oldu. Bilgisayarımdaki `main` bunu `git pull` ile öğrenir."

**Kontrol**

- Pull request sayfasında mor **Merged** rozeti var.
- `git log --oneline` en üstte `Merge pull request` satırını gösteriyor.

## Mola (1:00, 15 dk)

## Blok 5: ajanla git (1:15, 25 dk)

**Yap**

1. Temiz ağaç, yeni branch, ajan:

```bash
git status
git switch -c ajan
claude
```

2. Ajana şu görevi ver, bitince `/exit` ile çık:

```text
main.go'nun ekrana yazdığı çıktıyı kontrol eden bir test yaz. Commit atma.
```

3. Ajan ne yaptı? Özetine değil git'e sor:

```bash
git status
git diff
go test ./...
```

`git status`'ta görünen yeni dosyayı GoLand'de açıp oku.

4. Commit'le, gönder, pull request aç. Dosyanın adı farklıysa onu yaz.

```bash
git add main_test.go
git commit -m "Çıktı testini ekle"
git push -u origin ajan
gh pr create --fill
```

Bu pull request'i merge etme; Blok 6'da kullanılacak.

**Anlat**

- Açılış cümlesi: "Ajan kodu yazar, insan diff'i okur, git ikisinin arasındaki emniyet kemeridir."
- Beş kural:
  1. Ajanı temiz çalışma ağacında başlat: `git status` boş olmalı.
  2. Her görev ayrı dalda; ajan `main`'e dokunmaz.
  3. Çalışan her adımı commit'le: commit senin kayıt noktandır.
  4. Commit'ten önce diff'i oku; anlamadığın satırı commit'leme.
  5. Ajan yolunu kaybettiyse düzeltmeye uğraşma, son commit'e dön.
- `git status`: "Ajan bana ne yaptığını anlattı. Ben yine de git'e soruyorum; özet eksik olabilir, git eksik söylemez."
- `git diff`: "Dikkat: `git diff` yeni dosyaları göstermez, onları açıp okumam gerekir."
- `go test ./...`: "Ajanın 'testler geçiyor' demesi yetmez, kendim çalıştırıyorum."
- `git add main_test.go`: "`git add .` yazmıyorum. Yalnızca okuyup anladığım dosyayı ekliyorum."

**Kontrol**

- `go test ./...` çıktısı `ok` ile başlıyor.
- Açık pull request'te yalnızca test dosyası var.

## Blok 6: CI (1:40, 15 dk)

`ajan` dalında kal.

**Yap**

1. `.gitignore`'u aç, en alttaki `.github/workflows/ci.yml` satırını ve üstündeki açıklamayı sil, kaydet.
2. `.github/workflows/ci.yml`'i aç. **1. AŞAMA** başlığının altındaki satırları seç, Cmd+/ ile yorumdan çıkar, kaydet. `name:`, `on:` ve `jobs:` aynı hizada olmalı.

```bash
git status
git add .gitignore .github/workflows/ci.yml
git commit -m "CI ekle"
git push
gh pr view --web
```

Pull request sayfasında `test` kontrolünün yeşile dönmesini bekle.

3. Boz: `main.go`'da ilk yazının sonuna `!` ekle, kaydet. Testi güncelleme.

```bash
git commit -am "Çıktıyı değiştir"
git push
```

Kontrol kırmızıya döner. **Checks** sekmesinde `test` işinin logunu aç, `got` ve `want` satırlarını göster.

4. Geri al:

```bash
git revert --no-edit HEAD
git push
```

Yeşile dönünce **Merge pull request → Confirm merge → Delete branch**.

```bash
git switch main
git pull
git branch -d ajan
```

**Anlat**

- Açılış cümlesi: "Şimdiye kadar testi biz çalıştırdık. CI, aynı testi her pull request'te temiz bir makinede kendiliğinden çalıştırır. Unutmaz, üşenmez."
- `ci.yml`: "`on`: ne tetikler? Her pull request. `runs-on`: hangi makine? GitHub'ın her seferinde sıfırdan açtığı bir Ubuntu. `steps`: kodu al, Go'yu kur, testi çalıştır."
- Kırmızı: "Çıktıyı değiştirdim, testi güncellemeyi unuttum. CI çalıştırdı ve yakaladı."
- `git revert`: "Push edilmiş commit'i silmiyoruz; onu geri alan yeni bir commit atıyoruz. Geçmiş değişmez, üstüne eklenir."
- Merge: "Kural basit: kırmızıyken merge yok. Ajanın yazdığı kod da bu kapıdan geçti."

**Kontrol**

- Pull request yeşil kontrolle merge edildi.

## Blok 7: pipeline'da ajan (1:55, 15 dk)

**Yap**

1. Claude işini aç:

```bash
git switch -c claude-ci
```

`.github/workflows/ci.yml`'de **2. AŞAMA** başlığının altındaki satırları seç, Cmd+/ ile yorumdan çıkar, kaydet. `claude:` ile `test:` aynı hizada olmalı.

```bash
git add .github/workflows/ci.yml
git commit -m "CI'a Claude işini ekle"
git push -u origin claude-ci
gh pr create --fill
gh pr view --web
```

Bu pull request'te `claude` kendini atlar; beklenen bu. **Merge pull request → Confirm merge → Delete branch**.

```bash
git switch main
git pull
git branch -d claude-ci
```

2. Hatalı kodu ekle:

```bash
git switch -c yas
```

`main.go`'nun en sonuna şunu ekle, kaydet:

```go
// yas, doğum yılından yaşı hesaplar.
func yas(dogumYili int) int {
	return dogumYili - 2026
}
```

```bash
go test ./...
git add main.go
git commit -m "Yaş hesabını ekle"
git push -u origin yas
gh pr create --fill
gh pr view --web
```

Sayfada izle: `test` yeşile döner, sonra `claude` çalışır (bir iki dakika) ve hatayı anlatan bir yorum düşer.

3. Düzelt: satırı `return 2026 - dogumYili` yap, kaydet.

```bash
git commit -am "Yaş hesabını düzelt"
git push
```

`claude` yeniden çalışır ve hata bulmadığını yazar. **Merge pull request → Confirm merge → Delete branch**.

```bash
git switch main
git pull
git branch -d yas
```

**Anlat**

- Açılış cümlesi: "Yerelde ajan sizin terminalinizde, gözünüzün önünde çalışır. Pipeline'da onu bir olay tetikler, başında kimse yoktur, çıktısı bir yorumdur."
- `needs: test`: "Ajan testten sonra çalışır. Test kırmızıysa ajan hiç çalışmaz."
- `permissions`: "Ajanın bu repoda yapabilecekleri bu üç satır kadar: kodu okur, pull request'e yorum yazar. Kod yazamaz."
- ID satırları: "Bu dosyada anahtar yok. GitHub her koşuda 'bu koşu şu repodan geliyor' diyen kısa ömürlü bir kimlik verir, Claude tarafı onu tanır. Çalınacak bir şifre yok."
- İlk pull request'teki atlama: "Workflow dosyasını değiştiren bir pull request'te ajan çalışmaz. Kimse ajanın görevini pull request içinden değiştiremez."
- Yerelde yeşil test: "Testler geçiyor. Ama yeni fonksiyona bakan bir test yok."
- Claude'un yorumu: "Ajan hatayı buldu. Kodu değiştirmedi, merge'ü engellemedi, yalnızca yorum yazdı. Karar yine insanda."

**Kontrol**

- İlk yorumda Claude çıkarmanın ters yazıldığını söylüyor.
- Düzeltmeden sonraki yorumda hata bulmadığını yazıyor.

## Kapanış (2:10, 5 dk)

- "Commit kayıt noktasıdır, pull request inceleme kapısıdır, CI makinenin kontrolüdür. Ajan bu üçünün içinde çalışır."
- Sorular.

## Takılırsan

- `git push` şifre soruyor: `gh auth login`.
- Conflict'in ortasında vazgeçtin: `git merge --abort`.
- Dal değiştirdin ama dosya aynı kaldı: commit atmamışsın. Önceki dala dön, commit'le, yeniden geç.
- `claude` logunda "Skipping action due to workflow validation": o pull request workflow dosyasını değiştiriyor. Merge et; sonraki pull request'te çalışır.
- `claude` kırmızı ve logda `is_error: true`: Console'da **Workload identity → History** sekmesinde en üst kaydın `reason` satırına bak.
  - `match_subject_prefix`: kuralın subject'i bu repoyla eşleşmiyor.
  - `workspace_id_required`: `ci.yml`'de `anthropic_workspace_id` satırı eksik.
- `claude` işini tek başına yeniden çalıştırmak: pull request'in **Checks** sekmesinde `claude` satırının yanındaki yeniden çalıştır düğmesi.

## Zaman sıkışırsa

1. Blok 4'te **Files changed**'i hızlı geç.
2. Blok 6'da kırmızıyı göster, `git revert`'i anlat, hemen merge et.
3. Blok 7'de düzeltme adımını atla; ilk yorumu göstermek yeter.

Conflict çözmeyi (Blok 3) ve ajanın diff'ini okumayı (Blok 5) kesme.
