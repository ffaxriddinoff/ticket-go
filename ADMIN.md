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
| `/admin` | Avtomatik monitoringni yoqish/o‘chirish, foydalanuvchilar, faol obunalar, watch’lar, umumiy success/fail. Hisoblar ko‘rinib turganda har 30 soniyada yangilanadi. |
| `/admin/users` | Ism, username yoki Telegram ID bo‘yicha qidiruv; sahifalash; foydalanuvchi tafsilotlari va watch statistikasi. |
| `/admin/plans` | Free/Premium tarif yaratish, tahrirlash, faollashtirish/faolsizlantirish. |
| `/admin/subscriptions` | Foydalanuvchi tanlash, Premium berish, muddatni uzaytirish va bekor qilish. |

Umumiy success/fail `monitoring_stats` jadvalidagi jami hisobdan olinadi; o‘chirilgan watch’larning oldingi tekshiruvlari ham saqlanadi. Foydalanuvchi statistikasi uning **mavjud watch’lari** yig‘indisidir. Mos joy topilmagan xatosiz tekshiruv ham success hisoblanadi.

## Monitoring tugmasi

`/admin` boshidagi **Monitoring** tugmasi faqat Premium’ning 5 soniyalik va
Free’ning 1 daqiqalik avtomatik tekshiruvlarini boshqaradi. Holat
`monitoring_settings` jadvalida saqlanadi; tugmani o‘zgartirish restart talab qilmaydi.

Serverdagi scheduler uchun avvalgidek `.env`da `WATCH_MONITOR_ENABLED=true` bo‘lishi
kerak. `false` bo‘lsa, scheduler ishga tushmaydi va panelda konfiguratsiya haqidagi
izoh ko‘rinadi. Bunday serverda avval flag’ni yoqib, servisni bir marta qayta ishga
tushiring. Yangi migratsiya boshlang‘ich panel holatini shu flag’dan oladi.

O‘chirish davom etayotgan avtomatik batch’larning context’larini bekor qiladi va
keyingi batch’larni o‘tkazib yuboradi. Bekor qilingan tekshiruvlar success/fail,
`last_checked_at` va `last_check_error`ni o‘zgartirmaydi; lease tozalanadi. Watch’lar
faol holatda saqlanadi, foydalanuvchiga yangi banner chiqmaydi. Allaqachon tashqi
serverga yuborilgan so‘rovni ortga qaytarib bo‘lmaydi. Yoqilganda tekshiruvlar keyingi
odatdagi jadvaldan davom etadi.

Frontenddagi reys qidirish, E-ticket akkauntiga kirish, va `watch:check` /
`check:watches` qo‘lda bajariladigan console buyruqlari ishlayveradi. Yangi batch
boshlanishida sozlama bazadan o‘qiladi; o‘qish xatosida yangi batch boshlanmaydi.
Panel holati ko‘rinib turganda har 15 soniyada hamda oynaga qaytilganda yangilanadi.
Har o‘zgarishda admin ID va revision audit logga yoziladi. Hozirgi arxitekturadagi
kabi scheduler’ni faqat bitta API instance’da yoqing; panelni ham shu instance’ga
yo‘naltiring, shunda o‘chirish davom etayotgan batch’larni darhol bekor qiladi.

## Tarif va obuna qoidalari

Boshlang‘ich tariflarni yaratish uchun `make seed-plans` (serverda yangi binary bilan `./ticket-backend artisan db:seed --seeder=PlanSeeder --force`) ishlating. Seeder mavjud tarif kodlarini o‘zgartirmaydi.

| Tarif | Muddat (kun) | Faol watch | So‘m | Stars |
| --- | ---: | ---: | ---: | ---: |
| Free | 0 | 1 | 0 | 0 |
| Start | 2 | 2 | 5 000 | 25 |
| Plus | 7 | 3 | 12 000 | 60 |
| Premium | 30 | 5 | 30 000 | 150 |

- `free` — bepul tarifning o‘zgarmas kodi, muddati `0`. Boshqa kodlar pulli tarif sifatida ishlaydi, muddati `1–3650` kun.
- Tarif kodi yaratilgandan keyin o‘zgarmaydi. Nomi, muddati, narxlari, kuzatuv limiti va faolligi tahrirlanadi.
- Tarifni faolsizlantirish unga bog‘langan obunalarni ham faol emas deb hisoblashga olib keladi. Qayta faollashtirilganda hali muddati tugamagan obunalar yana ishlaydi.
- **Premium berish** — muddatni hozirdan boshlaydi, avvalgi muddatni almashtiradi.
- **Uzaytirish** — faol obunaning qolgan vaqtini saqlaydi. Tugagan bo‘lsa, hozirdan hisoblaydi. Parallel o‘zgarishlar transaction va qator lock’i bilan bajariladi.
- **Bekor qilish** — obunani hozir tugatadi; tarif havolasi saqlanadi, keyin uzaytirish mumkin. Free limitiga sig‘gan eng eski faol watch’lar free monitoring tartibida davom etadi. Ortiqchalari pauzaga tushadi, lekin o‘chirilmaydi.
- `max_watches` — faol, safari hali o‘tmagan kuzatuvlar limiti. Yaratish, davom ettirish va eskirgan faol kuzatuvni yangi sanaga ko‘chirishda tekshiriladi. Pauzadagi watch limitga kirmaydi. Tarif muddati tugasa yoki tarif limiti kamaytirilsa, rejalashtirilgan har daqiqalik tekshiruv ortiqchalarini pauzaga qo‘yadi.
- Faol Free tarifi mavjud bo‘lmasa, standart Free limiti 1 ta. Faol Free tarifi yaratilgach limit uning qiymatidan olinadi. Narxlarni saqlash to‘lovni avtomatik yechmaydi.

Foydalanuvchining `/plans` sahifasi `GET /api/v1/plans` orqali faol tariflarni ko‘rsatadi. `GET /api/v1/me` javobidagi `plan` amalda foydalanilayotgan tarif (muddati tugagan Premium o‘rniga Free). Standart Free tarifida `id: null`. Limitga yetgan yangi kuzatuv yoki davom ettirish so‘rovi `422 watch_limit_reached` qaytaradi.

## API

Barcha yo‘llarning prefiksi `/api/v1/admin`. Header: `Authorization: tma <initData>`, yozish amallarida `Content-Type: application/json`.

| Method | Yo‘l | Vazifa |
| --- | --- | --- |
| GET | `/dashboard` | Umumiy hisoblar |
| GET | `/monitoring` | Monitoring holati, server ruxsati, revision va oxirgi o‘zgarish vaqti |
| PATCH | `/monitoring` | `{"enabled": false}` yoki `{"enabled": true}`; admin uchun avtomatik tekshiruvlarni boshqarish |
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
