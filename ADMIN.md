# Admin panel

Vue frontend ichidagi `/admin` sahifalari Goravel’ning `/api/v1/admin` API’siga ulanadi. Profil javobida `is_admin: true` bo‘lsa, **Admin panel** tugmasi ko‘rinadi.

## O‘rnatish

Yangi backend binary’ni yuklagandan so‘ng, serverdagi backend papkasida:

```sh
./ticket-backend artisan migrate
./ticket-backend artisan admin:grant TELEGRAM_ID
sudo systemctl restart ticket-backend
```

`TELEGRAM_ID` o‘rniga kerakli foydalanuvchining raqamli Telegram ID’sini yozing. U avval Mini App orqali kirib, `users` jadvalida mavjud bo‘lishi kerak. Lokal loyihada buyruqlarni `go run . artisan ...` orqali ham bajarish mumkin.

Frontend’ni ham qayta build/deploy qiling. Profilni yangilang va **Admin panel** tugmasini bosing. Nginx’dagi mavjud SPA sozlamasi (`try_files $uri $uri/ /index.html`) `/admin/*` manzillarini ham ochadi; `/api/` esa backend’ga proxy qilinishi kerak.

Huquqni qaytarib olish:

```sh
./ticket-backend artisan admin:revoke TELEGRAM_ID
```

Har bir admin API so‘rovi Telegram imzosini tekshiradi va `is_admin` qiymatini bazadan qayta o‘qiydi. Huquqni API orqali berish yoki o‘zgartirish mumkin emas. `TELEGRAM_AUTH_MOCK` faqat `APP_ENV=local` bo‘lganda ishlaydi; production’da Telegram orqali kirish talab qilinadi.

## Sahifalar

| Manzil | Imkoniyatlar |
| --- | --- |
| `/admin` | Foydalanuvchilar, faol obunalar, watch’lar, umumiy success/fail. Ko‘rinib turganda har 30 soniyada yangilanadi. |
| `/admin/users` | Ism, username yoki Telegram ID bo‘yicha qidiruv; sahifalash; foydalanuvchi tafsilotlari va watch statistikasi. |
| `/admin/plans` | Free/Premium tarif yaratish, tahrirlash, faollashtirish/faolsizlantirish. |
| `/admin/subscriptions` | Foydalanuvchi tanlash, Premium berish, muddatni uzaytirish va bekor qilish. |

Umumiy success/fail `monitoring_stats` jadvalidagi jami hisobdan olinadi; o‘chirilgan watch’larning oldingi tekshiruvlari ham saqlanadi. Foydalanuvchi statistikasi uning **mavjud watch’lari** yig‘indisidir. Mos joy topilmagan xatosiz tekshiruv ham success hisoblanadi.

## Tarif va obuna qoidalari

- `free` — bepul tarifning o‘zgarmas kodi, muddati `0`. Boshqa kodlar pulli tarif sifatida ishlaydi, muddati `1–3650` kun.
- Tarif kodi yaratilgandan keyin o‘zgarmaydi. Nomi, muddati, narxlari, kuzatuv limiti va faolligi tahrirlanadi.
- Tarifni faolsizlantirish unga bog‘langan obunalarni ham faol emas deb hisoblashga olib keladi. Qayta faollashtirilganda hali muddati tugamagan obunalar yana ishlaydi.
- **Premium berish** — muddatni hozirdan boshlaydi, avvalgi muddatni almashtiradi.
- **Uzaytirish** — faol obunaning qolgan vaqtini saqlaydi. Tugagan bo‘lsa, hozirdan hisoblaydi. Parallel o‘zgarishlar transaction va qator lock’i bilan bajariladi.
- **Bekor qilish** — obunani hozir tugatadi; tarif havolasi saqlanadi, keyin uzaytirish mumkin. Watch’lar o‘chmaydi yoki pauzaga tushmaydi; free monitoring tartibida davom etadi.
- `max_watches` hozir tarif sozlamasi sifatida saqlanadi; watch yaratishga avtomatik limit qo‘yish hali ulanmagan. Narxlarni saqlash to‘lovni avtomatik yechmaydi.

## API

Barcha yo‘llarning prefiksi `/api/v1/admin`. Header: `Authorization: tma <initData>`, yozish amallarida `Content-Type: application/json`.

| Method | Yo‘l | Vazifa |
| --- | --- | --- |
| GET | `/dashboard` | Umumiy hisoblar |
| GET | `/users` | Foydalanuvchilar ro‘yxati |
| GET | `/users/{id}` | Foydalanuvchi va watch hisoblari |
| GET | `/users/{id}/watches` | Foydalanuvchining watch’lari |
| GET | `/plans` | Tariflar |
| POST | `/plans` | Tarif yaratish |
| PATCH | `/plans/{id}` | Tarifni tahrirlash |
| GET | `/subscriptions` | Pulli tarifga bog‘langan foydalanuvchilar, jumladan muddati tugaganlar |
| POST | `/subscriptions/{user_id}` | Premium berish: `{"plan_id": 2, "days": 30}` |
| PATCH | `/subscriptions/{user_id}/extend` | Uzaytirish: `{"days": 30}` |
| DELETE | `/subscriptions/{user_id}` | Obunani bekor qilish |

Ro‘yxat query’lari: `q`, `page` (1 dan), `per_page` (1–50), `status=all|active|inactive`. Watch ro‘yxatida faqat sahifalash ishlatiladi. Natija: `{"data": [...], "meta": {"page": 1, "per_page": 15, "total": 21, "last_page": 2}}`.

Tarif yaratish/tahrirlashda to‘liq body yuboriladi:

```json
{
  "code": "premium",
  "name": "Premium",
  "duration_days": 30,
  "max_watches": 20,
  "price_uzs": 29000,
  "price_stars": 100,
  "is_active": true
}
```

Narxlar `null` ham bo‘lishi mumkin. Server faqat ruxsat etilgan DTO maydonlarini qabul qiladi; foydalanuvchi roli bu body orqali o‘zgarmaydi. Xatolar: `401` — Telegram kirishi, `403` — admin huquqi yo‘q, `404` — user/tarif topilmadi, `409` — tarif kodi band, `422` — noto‘g‘ri qiymatlar yoki faol pulli tarif talab qilinadi.

Admin tomonidan tarif va obuna o‘zgarishlari logga admin/foydalanuvchi/tarif ID’lari bilan yoziladi. Pprof va runtime diagnostikasi ushbu bosqichga kiritilmagan.
