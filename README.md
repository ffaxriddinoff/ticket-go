<div align="center">

<img src="docs/assets/logo.svg" width="390" alt="Railway Ticket" />

**Poyezd safarlari uchun Telegram Mini App.**

Yo‘nalish va sanani tanlang. Poyezd va joy filterlari bilan kuzatuv yarating.

**Go · Goravel · PostgreSQL · Vue 3 · TypeScript**

[Ilovani ochish](https://bilet.amusoft.uz) · [Serverga o‘rnatish](DEPLOY.md)

</div>

## Ko‘rinish

<p align="center">
  <img src="docs/assets/home.jpg" width="260" alt="Railway Ticket — asosiy sahifa" />
  <img src="docs/assets/watch-form.jpg" width="260" alt="Kuzatuv yaratish — safar va joy filterlari" />
</p>

## Imkoniyatlar

- Telegram orqali kirish va foydalanuvchi profili.
- O‘zbekcha, ruscha va inglizcha bekatlar; E-ticket’dan reys qidirish.
- Kuzatuv yaratish, tahrirlash, pauza/davom ettirish va o‘chirish.
- Poyezd, plaskart/kupe, pastki/yuqori, bokovoy va tezyurar klass filterlari.
- Cheklangan goroutine pool: premium — 5 s, free — 60 s; Telegram xabarlari va dedup.
- Admin panel: foydalanuvchilar, tariflar, Premium obunalar va monitoring statistikasi.

> Monitoring’ni yoqish, API va filter qoidalari: **[MONITORING.md](MONITORING.md)**.
> Admin ruxsatini berish va panelni ishga tushirish: **[ADMIN.md](ADMIN.md)**.

## Ishga tushirish

Bu repo **Goravel backend** uchun. Rasmlardagi Vue frontend alohida loyihada joylashgan.

Go 1.25+ va PostgreSQL kerak. Baza yarating, `.env.example`dan `.env` nusxasini olib, `DB_*` va `TELEGRAM_BOT_TOKEN` qiymatlarini sozlang.

```sh
cp .env.example .env
go mod download
make key-generate
make migrate-up
make run
```

API: `http://127.0.0.1:8080/api/v1`. Telegram so‘rovlari `Authorization: tma <initData>` header’i bilan yuboriladi.

```sh
./artisan watch:check 1   # Xabar yubormasdan tekshirish
./artisan check:watches --tier=free   # Free kuzatuvlarni tekshirish
make help                # Barcha buyruqlar
```

Ubuntu, Nginx va systemd bilan deploy: **[DEPLOY.md](DEPLOY.md)**.
