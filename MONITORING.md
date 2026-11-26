# Watch API va monitoring

## API

Barcha `/api/v1` so‘rovlari mavjud Telegram middleware orqali o‘tadi. Watch faqat egasiga qaytariladi yoki o‘zgartiriladi; boshqa foydalanuvchining ID’si uchun `404` qaytadi.

| Method | Endpoint | Natija |
| --- | --- | --- |
| GET | `/watches` | Foydalanuvchining watch’lari |
| GET | `/watches/{id}` | Bitta watch |
| POST | `/watches` | Yaratish, `201`; darhol faol bo‘ladi |
| PATCH | `/watches/{id}` | Sozlamalarni almashtirish, `200`; pauza holati saqlanadi |
| PATCH | `/watches/{id}/pause` | Pauza, `204` |
| PATCH | `/watches/{id}/resume` | Davom ettirish, `204`; o‘tgan sana uchun `422` |
| DELETE | `/watches/{id}` | O‘chirish, `204` |

Yaratish va tahrirlash uchun bir xil to‘liq body yuboriladi. PATCH’da ham `from`, `to`, `trip_date` kerak; filterlar ixtiyoriy:

```json
{
  "from": "2900000",
  "to": "2900790",
  "trip_date": "2026-11-02",
  "filters": {
    "trains": ["056Ч"],
    "wagon_types": ["platzkart"],
    "position": "lower",
    "zone": "no_side",
    "classes": []
  }
}
```

Bo‘sh `trains`, `wagon_types`, `classes` — cheklov yo‘q. Yangi sozlamalarda vagon turi faqat `platzkart` yoki `coupe`; klasslar `economy`, `business`, `vip`. Position: `all`, `lower`, `upper`; zone: `all`, `no_side`. Sana `APP_TIMEZONE` bo‘yicha bugundan oldin bo‘lmasligi kerak. Bekat kodlari statik katalog orqali tekshiriladi.

Javobda qo‘shimcha `last_checked_at`, `last_notified_at`, `last_check_error` bor. `trip_date` — vaqt zonasiz kalendar sana: `models.Date` bazaga `YYYY-MM-DD` satrini yozadi. Bu pgx simple protocol’da mahalliy yarim tun UTC’ga o‘tib, oldingi kunga siljishining oldini oladi. Boshqa vaqtlar API’da ISO 8601 UTC formatida; ilovadagi sana hisoblari `APP_TIMEZONE=Asia/Tashkent` bilan bajariladi.

## Filter qanday ishlaydi

1. Tanlangan poyezd raqamlari va vagon turlari.
2. `freeSeats > 0` bo‘lgan vagon guruhlari.
3. Tezyurar klasslari — Afrosiyob va Jaloliddin Manguberdi uchun. `2Е` — ekonom, `1С` — biznes, `1В` — VIP; kirill/lotin harflari normalizatsiya qilinadi. Klass bo‘yicha bo‘sh joy tarifning `freeSeats` qiymatidan olinadi. Oddiy yotoqli vagon tarifidagi `freeSeats=0` uning o‘rni yo‘q degani emas.
4. Position va zone **birgalikda**, aynan bir vagon guruhi ichida tekshiriladi: pastki = `down + lateralDn`, yuqori = `up + lateralUp`. Plaskartda `no_side` tanlansa faqat `down`/`up` olinadi. Kupe, SV va o‘rindiqlida bokovoy cheklovi qo‘llanmaydi. `freeComp` joylar soniga qo‘shilmaydi. `seatDetail=null` bo‘lsa aniq pastki/yuqori joyni tasdiqlamaymiz; `all` uchun `freeSeats` yetadi.
5. Jo‘nab ketgan poyezdlar xabarga kiritilmaydi. E-ticket sanasi Toshkent vaqti sifatida o‘qiladi.

Monitoring E-ticket’ni `uz` tilida chaqiradi; foydalanuvchining interfeys tili mapping’ni o‘zgartirmaydi. Bo‘sh `directions`, `cars: []` — muvaffaqiyatli, lekin mos joy yo‘q. Qidiruv API’si esa `cars: []` bo‘lgan poyezdni ham frontendga qaytaradi: foydalanuvchi keyinchalik joy ochilishini kuzatishi mumkin.

`cars` bu endpointda vagon **guruhlari**; alohida joy raqamlari emas. Hozirgi monitoring uchun login talab qiladigan v1 endpoint kerak emas.

## Serverda yoqish

Avval yangi binarni yuklang va migratsiyani bajaring:

```sh
cd /var/www/ticket-backend
./ticket-backend artisan migrate
```

`.env`:

```dotenv
APP_TIMEZONE=Asia/Tashkent
TELEGRAM_BOT_TOKEN=YOUR_BOT_TOKEN
TELEGRAM_TIMEOUT=10
ETICKET_BASE_URL=https://eticket.uzrailpass.uz/api/v3
ETICKET_TIMEOUT=10
HTTP_REQUEST_TIMEOUT=15
WATCH_MONITOR_ENABLED=true
WATCH_MONITOR_WORKERS=4
WATCH_MONITOR_CHECK_TIMEOUT=45
```

```sh
sudo systemctl restart ticket-backend
sudo journalctl -u ticket-backend -f
```

Bot foydalanuvchiga yozish huquqiga ega bo‘lishi kerak: foydalanuvchi botni ochib, `/start` bosgan yoki Mini App orqali yozish ruxsatini bergan bo‘lsin. Telegram xatosi bo‘lsa `last_check_error` va logda ko‘rinadi.

Alohida cron, queue yoki worker jarayoni kerak emas: Goravel scheduler API jarayonining ichida ishlaydi. Premium har **5 soniyada**, free har **60 soniyada** batch sifatida tekshiriladi. Yangi watch navbatdagi batchda boshlanadi. `WATCH_MONITOR_ENABLED=false` — jadval o‘chiq; API va qo‘lda tekshirish ishlaydi.

`WATCH_MONITOR_ENABLED=true` bo‘lgan serverda admin paneldagi **Monitoring** tugmasi
ikkala avtomatik jadvalni restart qilmasdan yoqadi/o‘chiradi. Holat
`monitoring_settings` jadvalida saqlanadi va restartdan keyin saqlanib qoladi;
birinchi migratsiyada boshlang‘ich qiymat `.env` flag’idan olinadi. Sozlama yo‘q
yoki bazadan o‘qilmasa, yangi avtomatik batch boshlanmaydi. O‘chirilganda davom
etayotgan avtomatik tekshiruvlar bekor qilinib, watch lease’lari tozalanadi;
success/fail, oxirgi tekshiruv vaqti va xatosi o‘zgarmaydi. Reys qidirish,
E-ticket’ga login, hamda qo‘lda console tekshiruvi bu tugmaga bog‘lanmagan.

Premium mezoni: `users.plan_id` mavjud, plan faol, `plans.code != free` va `subscription_expires_at` kelajakda. Qolganlari free. Obunalarni admin paneldan boshqarish mumkin; to‘lov integratsiyasi hali ulanmagan.

Faol va safari o‘tmagan kuzatuvlar soni amaldagi tarifning `max_watches` qiymati bilan cheklanadi. Yaratish/davom ettirish so‘rovlari foydalanuvchi qatori lock’i bilan bajariladi. Har daqiqalik batch tarif muddati tugashi yoki limit kamayishi oqibatida limitdan oshgan foydalanuvchilarni topib, eng eski faol kuzatuvlarni qoldiradi va ortiqchalarini pauzaga tushiradi.

Ikki batch bir monitor obyektini ishlatadi va jami `WATCH_MONITOR_WORKERS` ta tekshiruv bilan cheklanadi (1–32). ID’lar 100 tadan o‘qiladi. Oldingi batch tugamasa ayni tier’ning keyingi tick’i o‘tkaziladi; katta yukda interval kafolatlangan yakunlash vaqti emas. Bir xil yo‘nalish/sana so‘rovlari birlashtiriladi; muvaffaqiyatli javob ikki soniya saqlanadi, keyingi premium tick’dan oldin eskiradi. Xatolar keshlanmaydi.

Bitta API instance’da scheduler’ni yoqing. Bir nechta instance ishlatilsa qolganlarida `WATCH_MONITOR_ENABLED=false` qiling. PostgreSQL lease parallel bir watch’ni ikki worker ishlashidan himoya qiladi, ammo tarqatilgan umumiy rate limiter vazifasini bajarmaydi.

## Qo‘lda tekshirish

Quyidagilar Telegram xabari yubormaydi, dedup holatini o‘zgartirmaydi; tekshirish vaqti/xatosi yoziladi:

```sh
./ticket-backend artisan watch:check 1
./ticket-backend artisan check:watches --tier=free
./ticket-backend artisan check:watches --tier=premium
```

Xabar yuborish kerak bo‘lsa alohida yoqing:

```sh
./ticket-backend artisan watch:check --notify 1
./ticket-backend artisan check:watches --tier=all --notify
```

`watch checked: ... total=... matched=... seats=... notify=...`, `watch notification sent` va `watch check failed` loglari orqali tekshiring. E-ticket/Telegram xatosi boshqa watch’larning tekshiruvini to‘xtatmaydi. Jarayon yopilganda tekshiruv context’lari bekor qilinadi. Crash’dan keyin muddati o‘tgan lease navbatdagi batchda olinadi.

## Tekshiruvlar statistikasi

Yangi binarni yuklagandan so‘ng `artisan migrate` bajaring. `20261025000001_add_monitoring_stats` migratsiyasi `watches.success_count`, `watches.fail_count` va umumiy hisob uchun `monitoring_stats` jadvalidagi bitta qatorni yaratadi.

```sh
# Umumiy hisob
./ticket-backend artisan monitor:stats

# Bitta watch hisobi, uning oxirgi tekshiruv vaqti va mavjud xatosi
./ticket-backend artisan monitor:stats --watch=12
```

Komanda bazani o‘qiydi; E-ticket tekshiruvi yoki Telegram xabari yuborishni boshlamaydi. Jadval o‘chiq turganda ham statistikani ko‘rish mumkin. Sana/vaqtlar `APP_TIMEZONE` bilan ko‘rsatiladi.

- **Jami** = success + fail; faqat yakunlangan, hali ham amaldagi watch sozlamalariga tegishli tekshiruvlar hisoblanadi.
- **Success** — E-ticket javobi va filterlar xatosiz qayta ishlangan, kerak bo‘lsa Telegram xabari muvaffaqiyatli yuborilgan. Mos joy yo‘qligi ham success. Takroriy xabar yoki Telegram retry muddati sabab yuborish o‘tkazib yuborilgan muvaffaqiyatli qidiruv ham success.
- **Fail** — boshlangan qidiruv/filter/Telegram bosqichida xato, timeout yoki panic. Telegram xatosi bitta fail sifatida sanaladi.
- Pauza, o‘tgan safar sanasi, band lease yoki tier mos kelmagani sabab o‘tkazib yuborilgan watch hisoblanmaydi. Jarayon yopilishi sabab `context.Canceled` bilan bekor qilingan, shuningdek ish davomida pauza/tahrir/o‘chirish bilan eskirgan tekshiruvlar ham hisobga kirmaydi.
- Bir xil yo‘nalishdagi watch’lar javobni birgalikda ishlatsa ham, har bir watch alohida sanaladi. Bu E-ticket’ga yuborilgan HTTP so‘rovlari soni emas. Qo‘lda `watch:check` va `check:watches` ham shu hisobga kiradi.
- Watch va umumiy hisob bir tranzaksiyada SQL orqali atomik oshiriladi. Pauza/davom/tahrir hisobni o‘chirmaydi. Watch o‘chirilganda umumiy statistika saqlanadi; shu sabab umumiy hisob qolgan watch’lar yig‘indisidan katta bo‘lishi mumkin.
- Hisob migratsiya qo‘llangan vaqtdan noldan boshlanadi; oldingi loglardan tarix tiklanmaydi. Restartdan keyin saqlanadi. Baza ishlamasa yoki jarayon natijani yozishdan oldin majburan o‘ldirilsa, yozilmagan tekshiruvni hisoblash imkoni yo‘q; bunday xatolar logda qoladi.

Watch API javoblariga `success_count`, `fail_count`, `total_checks` ham qo‘shilgan. Umumiy hisobga ochiq HTTP endpoint qo‘shilmagan; hozircha uni serverdagi Artisan komandasi orqali ko‘rasiz.

## Takroriy xabar va parallel o‘zgarishlar

- Mos poyezd/vagon/klass to‘plamining hash’i bazada saqlanadi. Tartib o‘zgarishi, faqat narx yoki joylar soni o‘zgarishi yangi xabar chiqarmaydi.
- Mos joy butunlay yo‘qolsa hash tozalanadi; keyin yana ochilsa xabar keladi. Tahrirlash va pauzadan davom ettirish ham yangi kuzatuv siklini boshlaydi.
- Xabar muvaffaqiyatli yuborilgandan keyingina hash yangilanadi. Xatoda kamida 60 soniya kutiladi; `429 retry_after` uzunroq bo‘lsa shu muddat olinadi; `400/403` uchun bir soat.
- Har bir tekshiruvda token va muddati bor lease olinadi. Pause/edit revision’ni oshiradi va eski tekshiruvni yaroqsiz qiladi. Telegram yuborishdan oldin egasi, revision, faol holat, sana va subscription tier qayta tekshiriladi.
- Yakuniy yuborish paytida watch qatori lock qilinadi. Shu paytda kelgan pauza/o‘chirish qisqa yuborish tugashini kutishi mumkin. Allaqachon yuborilgan xabarni pauza orqaga qaytarmaydi.
- Telegram xabarni qabul qilgach, DB commit’dan oldin jarayon o‘lsa yoki javob yo‘qolsa, keyingi urinishda takror kelishi mumkin. Telegram `sendMessage` idempotency key bermaydi; bu yerda mutlaq exactly-once kafolati yo‘q.

Telegram API shartnomasi va limitlari: [sendMessage](https://core.telegram.org/bots/api#sendmessage), [ResponseParameters](https://core.telegram.org/bots/api#responseparameters), [Bots FAQ](https://core.telegram.org/bots/faq#my-bot-is-hitting-limits-how-do-i-avoid-this). Kod bitta chat uchun 1.1 soniya, umumiy 50 ms oraliq saqlaydi; `429` ham qayta ishlanadi. `TELEGRAM_API_URL` odatda berilmaydi (`https://api.telegram.org`); lokal Bot API yoki vaqtinchalik mock uchun almashtirish mumkin. Tokenli so‘rov URL’i logga yozilmaydi.
