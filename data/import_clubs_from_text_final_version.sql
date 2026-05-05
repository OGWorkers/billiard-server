-- Импорт клубов из текстового списка формата:
-- Город
--   - Название — Адрес | тел: +7...
--
-- Что заполняется в таблице clubs:
-- slug, name, description, photo_url, country, city, address, latitude, longitude, contact_phone, created_at, updated_at
--
-- Остальные поля оставляются пустыми/NULL:
-- description = '', photo_url = NULL, country = '', latitude/longitude = NULL
--
-- ВАЖНО:
-- 1) Вставь полный текст из файла дбдбд.txt вместо маркера __PASTE_SOURCE_TEXT_HERE__.
-- 2) Скрипт рассчитан на PostgreSQL.
-- 3) Чтобы не падать на повторном запуске, используется ON CONFLICT (slug) DO NOTHING.

WITH source_text AS (
    SELECT $raw$

Петропавловск

  - Сова — Улица Ивана Шухова, 33а
  - Сам-Гор — Улица Советская, 26
  - Dostar — Улица Ульянова, 49
  - IQ Club — Улица Аягана Шажимбаева, 85
  - Пирамида — Улица Конституции Казахстана, 74

Талдыкорган

  - Forever — Мукатова улица, 8
  - Аристократ — Улица Акын Сара, 122/136
  - Nuraidin&K — Казахстанская улица, 167
  - Alladin — Улица Н. Алдабергенова, 229
  - Dana — Улица Т. Рустембекова, 142
  - Ива — Микрорайон Гарышкер, 1/1

Кокшетау

  - Легенда — Улица Талгата Бегельдинова, 80/1
  - 7-я Луза — Проспект Нурсултана Назарбаева, 2д
  - Сармат — Улица Еркина Ауельбекова, 139а
  - Старт — Улица Мажита Джандильдинова, 102
  - Федерация бильярдного спорта — Улица Жамбыла Жабаева, 177

Темиртау

  - Abricol — Проспект Бауыржана Момышулы, 22/1
  - Wellness — Улица Караганды, 112
  - Свояк — Проспект Мира, 2

Экибастуз

  - Gentlemen club — Бульвар К. Сатпаева, 24/2
  - Бильярдный клуб — (Адрес не указан)

Жезказган

  - Dragon — Улица Асылбекова, 32
  - Аль-Таир — Улица Сарыарка, 4а

Туркестан

  - Khan — Наурызым улица, 12
  - Baron — 160-й квартал, 25/2
  - Almaty Billiard Club — Микрорайон Жана Кала, 36а
  - Demal — Улица Жолбарысхан, 1/5
  - Lider Cup — Проспект Жибек жолы Шауелдира, 4Б
  - Luza7 billiard — Проспект Жибек жолы Шауелдира, 2
  - Vip Billiard — 160-й квартал, 25/3
  - Chicago — Улица Кенесары, 1/2
  - Шавгар — Улица Ерубаева, 142
  - Moskva — Проспект Жибек жолы, 10
  - Jamad — Улица 10 лет Независимости, 1а
  - Alfa — (Адрес не указан)
  - Zabey Bar — Тәуке хан проспект, 301
  - Magnat — Нарбаев улица, 145Б
  - Фора — (Адрес не указан)
  - Podval — Проспект Жибек жолы Шауелдира, 62
  - Хан Али — Жарылқапов улица, 194
  - Қарабатыр — Улица 22 Марта, 1
  - Royal city — Улица Ерубаева, 223/1
  - Бильярдный клуб — Улица Мустафы Шокая, 83
  - Шаңырақ — Улица Нышанова, 6/3
  - Ұлы дала — Улица Ерубаева, 11
  - Бильярдный зал — Улица Кожанова, 31
  - Naizza lux — С. 30 лет Казахстана
  - Бильярдный клуб — Улица Балахаев, 45Б
  - Бильярдный клуб — Улица Коркыт Ата, 56

Костанай

  - Quantum — Улица Дощанова, 137а
  - Остров — Улица Камшат Доненбаевой, 51
  - Jastar — Улица Генерала Арыстанбекова, 21А
  - Шеффилд — Улица Карбышева, 81
  - Централ — Улица Гоголя, 89
  - Феникс — Улица Баймагамбетова, 169
  - Бар — Улица Дмитрия Герасимова, 2В

Актау

  - Billiard Time — 17-й микрорайон, 29
  - Diamant — 14-й микрорайон, 50
  - Gentlemen Billiard — 4-й микрорайон, 7
  - Адмирал — 14-й микрорайон, 50
  - Aristo club — 1-й В микрорайон, 12
  - Кок Найза — Микрорайон 29А, 17/1
  - Batys Billiard — 14-й микрорайон, 61/2
  - Naizza — Микрорайон 6А, 23/5
  - Aisultan — 28-й микрорайон, 59
  - Пик — 29-й микрорайон, 226
  - Акжол — 25-й микрорайон, 5
  - Керемет — Промышленная зона 9, 32
  - Emerald — Микрорайон 3А, 11а
  - Star — 40-й микрорайон, 2
  - Ак жол 2 — с. Атамекен, Жилмассив Арман, 390
  - Классик — Микрорайон Приморский-1, 1
  - S.B.Y Billiards — С. Баскудук
  - Kuat — Микрорайон 6А, 23/11
  - Свояк — Жанаозен, Улица Актау, 50а

Семей

  - BekTas — Улица Лебаева, 1Б
  - Tamyr — Улица Гагарина, 327
  - 888 — Проспект Шакарима, 109
  - Водолей — Кешрима Бозтаева улица, 4Б
  - Шаровня — Засядко улица, 89
  - 555 — Улица Посмакова, 94
  - Фаворит — Улица Шугаева, 162/1
  - Барс — Улица Чехова, 119/1
  - Пирамида — Квартал Б, 3/1
  - Алтын орда — Улица Глинки, 15
  - Кел — Проспект Шакарима, 38а

Кызылорда

  - Black ball — Улица Коркыт Ата, 173
  - It`s my dream — Улица Тажибаева, 20
  - Start Loft — Ходжа Ахмеда Яссави улица, 23
  - Albion — Улица Амангельды Иманова, 92 к1 | тел: +77077061004
  - Atlas — Ходжа Ахмеда Яссави улица, 7
  - Aventador — Улица Алихана Бокейхана, 62а
  - Сыр Арасан — Улица Абулхаир хана, 77
  - Million — Ходжа Ахмеда Яссави улица, ст 87
  - Bex — Улица Алихана Бокейхана, ст 44
  - Сатурн — Улица Мустафы Шокая, 215
  - Albion Billiard — Улица Амангельды Иманова, 92
  - Premium — Улица Текей батыра, 14 к1
  - Куаныш — Улица Аскара Бекзатхан, 2Б
  - Mergen — Проспект Абая, 48/2
  - Morris room — Проспект Астана, 58
  - Grand billiard hall — Улица Коркыт Ата, 125
  - Bau — 10-я улица, 1Б
  - Billiard club duplet — Проспект Нурсултана Назарбаева, 6
  - Акниет — Улица Желтоксан, 7
  - Марс — Улица Сырбая Мауленова, 29
  - Lion — Улица Женис, 131
  - Bratan kebab — Улица Ивана Журба, ст 98
  - Банкир — Улица Чимкентская, 11
  - Prime — Улица Айтеке би, 106
  - BC — Улица Кушербаева, 104
  - Gulnur — Улица Хасана Бектурганова, 72
  - Nek — Пос. Шиели
  - Nomad — Пос. Шиели, Улица Даулеткерея, 42
  - Satti — Пос. Шиели, Байтурсынова улица, 55
  - Азамат — Пос. Шиели, Улица Сейфуллина, 4в
  - Алтын сақа — Пос. Шиели, Улица Сейфуллина, 13г

Уральск

  - Harat`s Pub — Проспект Абая, 1
  - Habibi — Улица Маншук Маметовой, 97
  - Энергия — Улица Ескалиева, 175
  - Галактика — Проспект Абая, 61/1
  - Turan — Улица Тюленина, 49/7
  - Звезда — Улица Ихсанова, 72

Усть-Каменогорск

  - Континент — Улица Сагадат Нурмагамбетов, 46
  - Masse — Базовая улица, 8 к1
  - Choka club — Улица Антона Чехова, 31 / Улица Протозанова, 35
  - Brilliant — Улица Казахстан, 77/1
  - Time-out — Улица Кокжал Барака, 15/1
  - Oazis — Улица Кабанбай батыра, 41/2
  - Империя — Улица Протозанова, 17
  - Tемир-Хан GM & БЛ — Улица Кокжал Барака, 22а
  - Бильярдный зал ИП ОҚАН — с. Ахмирово, Улица Кайынды, 13/1

Атырау

  - PIRAMIDA CLUB — Микрорайон Авангард-3, 8а
  - Royal Palace — 5-я улица, ст44
  - Piramida — Улица Кенжебай Маденов, 5а
  - CityBrew — Адмирал Льва Владимирского улица, 27
  - Luza — Георгия Канцева улица, 18
  - Delux billiard club — Микрорайон Авангард-2, 6а
  - Бомонд — Улица Шукыр Еркинов, 2а
  - American pool bar — Улица Курмангазы, 84Б
  - The devil advocate — Улица Гинаят Абдрахманов, 20
  - Barakat бильярд — Муса Баймуханова улица, 43а
  - Promenade — Улица Толе би, 61Б

Тараз

  - Бай-Сұлу — Улица Колбасшы Койгельды, 262
  - Premium Billiard — Улица Сыпатай батыра, 8Б
  - 08 Billiards — Улица Айша биби, 236а
  - Atlantic spa — Улица Акбозова, 27
  - Сұлтан — Улица Бакбергенова, 1
  - Hamza — Улица Казыбек би, 167
  - Принц — Улица Санырак батыра, 53д
  - Seven — Улица Санырак батыра, 11/2
  - Nomad billiards club — Улица Ниеткалиева, 9
  - Мика — Проспект Толе би, 90а
  - Carambole-Pyramid — Жилмассив Телецентр, 14
  - Aibek — Переулок Аль-Фараби, 42а
  - Altyn orda — Улица Желтоксан, 77
  - Imperiya — Микрорайон Самал, 1
  - Garage Billiard — Проспект Жамбыла, 104
  - Халил — Улица Желтоксан, 74
  - Cosmos — Улица Туманбая Молдагалиева, 28
  - Мафия — Улица Капал, 16/7
  - Shah — Улица Аскарова, 186
  - Shar Nota — Улица Комратова, 133
  - Luza — Улица Кошеней, 66
  - Start billiard — Улица Кулжабаева, 2Б
  - Spin — Улица Колбасшы Койгельды, 17
  - Ballers — Улица Айша биби, 1Б
  - Каретный двор — Улица Сенкибая, 39
  - Adal — Микрорайон Каратау, 44а
  - Академия — Улица Аккозиева, 122
  - 255 — Улица Аскарова, 255
  - Қайнар — Улица Аскарова, 277Б
  - Нұрмир — Мангилик Ел улица, 1в
  - Арзу — Улица Чехова, 12
  - Zhualy — Улица Тауке хана, 14/16а
  - Бильярдный зал — Улица Сатпаева, 9а/1
  - Almaz — Улица Жусипа Баласагуна, 10

Караганда

  - Олимп — Улица Ермекова, 100
  - Harat`s Irish Pub — Проспект Нуркена Абдирова, 19
  - Max time — Проспект Строителей, 35
  - 7 не 8 — Улица Космонавтов, 150
  - Residenz — Проспект Бухар-жырау, 54Б / Улица Язева, 11
  - Әлем — Улица Муканова, 17а
  - Достар — Проспект Шахтёров, 2/1
  - Свояк — Проспект Бухар-жырау, ст46/1
  - Альфа — Улица Аманжолова, 29/2
  - Aziat — Улица Ермекова, 118/2
  - Go Bar — Улица Сатыбалдина, 7/4
  - Ronnie — Улица Высоковольтная, 2Б / Улица Космонавтов, 1а/10
  - 999 — Улица Гапеева, 17/3
  - Yamakasi — Улица Бытовая, 18/2
  - Camelot — 15-й микрорайон, 27/2
  - Qalqan Semser 09 — Проспект Республики, 47/1
  - Ак жол — Улица Штурманская, 21

Актобе

  - Бильярдный клуб — Трасса Актобе-Орск, 43/2
  - Game city park — 2-й микрорайон, 28
  - Амстердам — Проспект Абилкайыр-хана, 86в
  - Shymkent — Проспект Санкибай батыра, 39а
  - Кулагер — Проспект Алии Молдагуловой, 58Б
  - Емшан — Проспект Санкибай батыра, 22
  - 555 — Улица Акимжанова, 127
  - Metro game center — Улица Сактагана Баишева, 7
  - Royal — Улица Аз Наурыз, 4
  - Bono bowling — Проспект Санкибай батыра, 14/1
  - Kings Club Billiards — Проспект Алии Молдагуловой, 44
  - Дуплет — Проспект Алии Молдагуловой, 56г
  - Mr.Billiards_04 — Улица Арынова, 31
  - Master Billiard — Улица Абыл Таракулы, 12
  - King of bowling — Улица Кулымбетова, 152а
  - The gentlemen’s — Улица Акимжанова, 127а
  - Нур — Улица Газизы Жубановой, 56
  - Алтын Орман — (Кандыагаш) Проспект Тауелсиздик, 10

Шымкент

  - Shapagat — 178-й квартал, 12
  - Namys — Улица Жибек жолы, 100
  - Start billiard — Улица Аргынбекова, 4242А
  - LiveRPool — Улица Рыскулова, 58

Астана

  - Zodiak — Улица Кажымукан, 3
  - Зейд — Улица Агыбай батыра, 101
  - Дуплет — Проспект Бауыржан Момышулы, 2/7
  - Aramit — Кабанбай батыр проспект, 51/1
  - Asad — Улица Алексея Петрова, 21/1
  - V8 / Vector — Проспект Бауыржан Момышулы, 2а
  - АЗиЯ — Улица Сакена Сейфуллина, 1
  - Мерген — Улица Сыганак, 39/1
  - Асау — Улица Максут Нарикбаев, 10
  - Gladiator — Улица А 91, 12
  - Classic — Проспект Туран, 34Б
  - RizaBall — Проспект Бауыржан Момышулы, 12
  - Lehmann — Улица Кайым Мухамедханов, 4/1
  - Billiard House — Улица Сыганак, 14
  - Shara — Улица Балкантау, 68/1
  - Sky Luxe Hotel — Проспект Женис, 43
  - Kemel — Улица Каныш Сатпаев, 25
  - Dostar — Проспект Абая, 15
  - Хан — Улица Е-876, 6
  - Shubar — Улица Сейиткали Мендешев, 24
  - Берекет — Улица Кордай, 37а
  - Ботагоз — Улица Сыганак, 54
  - Svoy — Улица Ахмета Жубанова, 22
  - Start — Шоссе Коргалжын, 20
  - 16/25 — Проспект Улы Дала, 58/1
  - Аризона — Улица Алексея Петрова, 19
  - 222 — Улица Габит Мусрепов, 4/1 | Улица Беимбет Майлин, 35 | Улица Орхон, 61
  - Legendabillyard — Улица Кордай, 97
  - Goodman`s — Амангельды Иманова улица, 47/1
  - Zakat — Улица Аркайым, 2
  - 08 — Проспект Нургиса Тлендиева, 229
  - Шеф — Улица Шакена Айманова, 2
  - Бильярд 46/10 — Проспект Тауелсиздик, 46/10
  - Бек — Улица Ахмет Байтурсынулы, 33
  - Алтын шар — Кабанбай батыр проспект, 42
  - H-club — Улица Бейбитшилик, 54а
  - Highvill — Кабанбай батыр проспект, 43 блок B
  - Baseke — Улица Чингиз Айтматов, 46
  - Московский клуб — Улица Мухтара Ауэзова, 39
  - Elbrus — Улица Жумекен Нажимеденов, 39
  - Vip Volk — Улица Аксу-Аюлы, 14 | Улица Григория Потанина, 6/2 | тел: +77028279300
  - Монарх — Проспект Шакарим Кудайбердыулы, 7
  - 013 — Проспект Женис, 67
  - 7 Луза — Улица Габит Мусрепов, 14/2
  - Айтолкын — Улица Габит Мусрепов, 4/1
  - Rainbow — Проспект Магжана Жумабаева, 32/4
  - Визит — Проспект Абылай хана, 7/1
  - Prime — Улица Сарайшык, 5п
  - H_billiards — Улица Желтоксан, 2т | Проспект Мангилик Ел, 55/1
  - Әнші — Улица Исатай батыр, 36
  - Dos — Улица Кенесары, 52
  - Бильярдный клуб №1 — Проспект Республики, 42/1
  - Doda — Улица Ахмет Байтурсынулы, 49
  - K2 — Проспект Ракымжан Кошкарбаев, 34
  - Корона — Улица Ахмет Байтурсынулы, 33/2
  - Серілік — Улица Жумекен Нажимеденов, 62
  - Фабрика Classic — Улица Куйши Дина, 16/1
  - 8-ka — Проспект Ракымжан Кошкарбаев, 46/2

Алматы

  - Москва — Микрорайон Мамыр-4, 100Б
  - Ливерпуль — Улица Ришата и Муслима Абдуллиных, 70 | Улица Ауэзова, 3/1
  - Закати&Накати — Микрорайон Мамыр-4, 1а/2
  - Naizza — Микрорайон Айнабулак-3, 100а/2 | Улица Розыбакиева, 166Б | ЖК Alma City, улица Жунисова, 14/5
  - Status — Микрорайон Аксай-1а, 15
  - Dad Pool / Дад — Улица Толе би, 128 | Улица Емцова, 12/1
  - Stanley`s pool bar — Улица Гоголя, 44-51
  - Alatau / Гранд Алатау — Проспект Суюнбая, 2 к6 | Улица Саги Ашимова, 206а
  - Start-8 — Микрорайон Астана, 10/1
  - Speak Easy Billiards & Bar — Улица Жарокова, 290
  - Victoria — Улица Утеген батыра, 90
  - Cosa Nostra — Улица Байтурсынова, 113
  - Grand — Улица Казыбек би, 2
  - Мята Lounge Massaget — Улица Махамбет Утемисова, 67
  - Метро — Ораза Жандосова улица, 2Б
  - Bastau — Улица Шагабутдинова, 109а
  - 707 — Улица Толе би, 301Б
  - GabEr — Проспект Турара Рыскулова, 143в
  - Комок — Проспект Достык, 132Б
  - Billiard — Проспект Сейфуллина, 51/20
  - Талисман — Улица Калдаякова, 17
  - Хмельница — Улица Карасай батыра, 193
  - Billiard Time — Микрорайон Мамыр-4, 197а
  - Chimba Club — Проспект Дулати, 62
  - Premium — Проспект Серкебаева, 146/2
  - Парасат — Микрорайон Аксай-4, 112
  - Play Win — Улица Розыбакиева, 181Б
  - Hunter — Улица Остроумова, 2в
  - Era Billiard — Санаторий Алматы территория, 1а
  - Медина — Улица Яссауи, 2в
  - Namys billiards — Улица Латифа Хамиди, 1 стр
  - American Pie Bar & Москва — Улица Ришата и Муслима Абдуллиных, 50
  - Место встречи — Проспект Гагарина, 41
  - Fenix — Улица Пятницкого, 15/16
  - Жасмин — Улица Карасай батыра, 156а
  - Пирамида — 8-й микрорайон, 26а
  - Corona — Улица Жубанова, 20а
  - Свой Чужой — Улица Яссауи, 66а
  - Нап — Улица 2-я Вишневского, 3
  - Дуплет — Проспект Абая, 143
  - Diamond — Улица Ильяса Жансугурова, 350
  - Колизей — Микрорайон Астана, 4
  - Altyn saqa — Микрорайон Алмас, 71
  - Maximum — Улица Катаева, 190
  - Bazza — Проспект Сейфуллина, 404
  - 21 век — Улица Ильяса Жансугурова, 258
  - Turkish Billiard — Улица Кунаева, 38
  - Карамболь — Микрорайон Аксай-4, 70в
  - Ilnarus / Ильнарус — Улица Ильяса Жансугурова, 122 | Микрорайон Кокмайса, 27в
  - Khan Plaza — Улица Акан Серы, 165/1
  - БК — Улица Тауке хана, 200
  - Q-Ball — Улица Толе би, 285г
  - Биток — Улица Туркебаева, 86
  - Alma city — Улица Жунисова, 14/19
  - 999 — Микрорайон Калкаман-2, 8/3
  - Люмина — Улица Каныша Сатпаева, 90/30
  - К2 — Микрорайон 13-й Военный городок, 21Б
  - Joker Billiards Club — Улица Фаризы Онгарсыновой, 189
  - SkySport — Микрорайон Айнабулак-4, 172а
  - Эмир — Микрорайон Кокмайса, 27в/2
  - Trick shot — Улица Аспандиярова, 75 | Улица Аккайын, 2
  - Mahinur — Бурундайская улица, 39
  - TM — Сарыбулак улица, 10
  - Republic — Улица Толе би, 182
  - Бильярд на Поддубного — Улица Поддубного, 119
  - Royal — Улица Жапсарбаева, 68
  - Lider — Улица Мадениет, 59/1
  - Aibulan — Улица Айналмалы, 8Б
  - 147 billiards — с. Иргели, Улица Асыл Арман, 14
  - Time Out — Микрорайон Саялы, 34
  - Smart — Микрорайон Шугыла, 340/35 к14
  - Достар — Геологов улица, 1Б
  - Своячок — Гёте улица, 416Б
  - Нур — Улица Маметовой, 27
  - Восточный Рай — Улица Галилея, 2/3
  - Green Hall — Улица Герцена, 93а
  - S.B.Y — Микрорайон Айнабулак-4, 172а
  - Dos — Улица Аскар Сулейменов, 32
  - Достык — Микрорайон Шугыла, 340/3 к8
  - Narat — Улица Сухамбаева, 2/1
  - У Хаджи брата — Улица Жубанова, 20а
  - Zhadra4 — Кульджинский тракт, 1554

Кентау

  - Start — Өмірбеков улица, 3
  - Исма — Улица Момышулы, 50Б

Балхаш

  - Jeti Juldyz — Микрорайон Сабитовой, 15/1
  - Black billiards — Улица Желтоксан, 7/1
  - Start_time_club — Улица Василия Спицына, 16

Арыс

  - Villa — Улица Ергобек, 109в
  - ViP — Улица Азизаева, 1/11
  - Bula — Улица Сирлибек Баижанова, 43
  - Жанна — Улица Жусипбек Аймаутова, 26

Сатпаев

  - Daryn — Улица Ердена, 174

Аксу

  - Keremet — с. Карасу, Улица Жибек жолы, 1В
  - Жан — с. Аксу, Улы Жибек Жолы проспект, 205/3
  - Davran ata 013 — с. Аксу, Проспект Астана, 111Б
  - Бильярдный клуб — с. Аксу, Улица Курылысшы, 5
  - Бильярдный клуб — с. Аксу, Улица Шокана Уалиханова, 105/1
  - Бильярдный клуб — с. Аксу, Шаймерденова улица, 19а
  - Бильярдный клуб — Аксу (Павл. обл), Улица Донентаева, 17В

Конаев (Капчагай)

  - Дархан — 1-й микрорайон, 45Б
  - Свояк — Улица Достык, 4

Каскелен

  - Sensei — Каражанова улица, 1а
  - Royal — Улица Абен Омерали, 69/1
  - Батя — Проспект Абылай хана, 22
  - Baiterek — Улица Толе би, 42а
  - Бамбарбия Кергуду — с. Долан, Алматы-Бишкек трасса, 25а
  - 888 — Проспект Абылай хана, 186Б
  - Bilardo — Улица Конаева, 8
  - Бильярдный клуб — Проспект Абылай хана, 198а/1
  - Бильярдный клуб — Проспект Абылай хана, 66д
  - Бильярдный клуб — Проспект Абылай хана, 331а
  - Ser — Улица Учетный квартал 203, 8691а

Кульсары

  - Чужой — (Адрес не указан)

Риддер

  - Хан Тенгри — 4-й микрорайон, 39/1
$raw$::text AS payload
),
split_lines AS (
    SELECT
        row_number() OVER () AS ln,
        regexp_replace(line, '\r', '', 'g') AS raw_line,
        btrim(regexp_replace(line, '\r', '', 'g')) AS line
    FROM source_text,
         regexp_split_to_table(payload, E'\n') AS line
),
clean_lines AS (
    SELECT
        ln,
        raw_line,
        line
    FROM split_lines
    WHERE line <> ''
      AND line !~* '^Вот список клубов'
      AND line !~* '^данные для удобного чтения'
      AND line !~* '^Номера телефонов'
),
classified_lines AS (
    SELECT
        ln,
        raw_line,
        line,
        (raw_line ~ '^\s*-\s+') AS is_bullet,
        (raw_line ~ '^\S') AS is_city
    FROM clean_lines
),
sequenced AS (
    SELECT
        ln,
        line,
        is_bullet,
        is_city,
        SUM(CASE WHEN is_city THEN 1 ELSE 0 END) OVER (
            ORDER BY ln
            ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW
        ) AS city_group
    FROM classified_lines
),
cities AS (
    SELECT
        city_group,
        MAX(line) AS city
    FROM sequenced
    WHERE is_city
    GROUP BY city_group
),
itemized AS (
    SELECT
        s.ln,
        c.city,
        s.line,
        s.is_bullet,
        s.is_city,
        SUM(CASE WHEN is_bullet THEN 1 ELSE 0 END) OVER (
            ORDER BY s.ln
            ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW
        ) AS item_id
    FROM sequenced s
    LEFT JOIN cities c ON c.city_group = s.city_group
),
club_chunks AS (
    SELECT
        item_id,
        MAX(city) AS city,
        string_agg(
            CASE
                WHEN is_bullet THEN regexp_replace(line, '^\-\s*', '')
                WHEN NOT is_city THEN line
                ELSE NULL
            END,
            ' ' ORDER BY ln
        ) AS club_raw
    FROM itemized
    WHERE item_id > 0
    GROUP BY item_id
),
parsed AS (
    SELECT
        city,
        btrim(split_part(club_raw, '—', 1)) AS club_name,
        btrim(
            regexp_replace(
                split_part(club_raw, '—', 2),
                '\|\s*тел:\s*.*$',
                '',
                'i'
            )
        ) AS address_raw,
        NULLIF(
            btrim((regexp_match(club_raw, '\|\s*тел:\s*([+0-9][0-9\-\s]*)', 'i'))[1]),
            ''
        ) AS phone_raw
    FROM club_chunks
    WHERE club_raw LIKE '%—%'
),
normalized AS (
    SELECT
        city,
        club_name,
        CASE
            WHEN address_raw ILIKE '(Адрес не указан)%' THEN ''
            WHEN address_raw IS NULL THEN ''
            ELSE address_raw
        END AS address,
        CASE
            WHEN phone_raw ~ '^\+?[0-9]+' THEN phone_raw
            ELSE NULL
        END AS contact_phone
    FROM parsed
    WHERE club_name IS NOT NULL
      AND club_name <> ''
      AND city IS NOT NULL
      AND city <> ''
),
numbered AS (
    SELECT
        row_number() OVER (ORDER BY city, club_name, address) AS rn,
        city,
        club_name,
        address,
        contact_phone
    FROM normalized
)
INSERT INTO clubs (
    slug,
    name,
    description,
    photo_url,
    country,
    city,
    address,
    latitude,
    longitude,
    contact_phone,
    created_at,
    updated_at
)
SELECT
    format('bulk-20260504-%s', lpad(rn::text, 5, '0')) AS slug,
    club_name AS name,
    '' AS description,
    NULL AS photo_url,
    '' AS country,
    city,
    address,
    NULL AS latitude,
    NULL AS longitude,
    contact_phone,
    NOW() AS created_at,
    NOW() AS updated_at
FROM numbered
ON CONFLICT (slug) DO NOTHING;

-- 1) Создаём primary-филиал для импортированных клубов, если его ещё нет.
INSERT INTO club_branches (
    club_id,
    is_primary,
    city,
    address,
    contact_phone,
    latitude,
    longitude,
    created_at,
    updated_at
)
SELECT
    c.id,
    TRUE,
    c.city,
    c.address,
    c.contact_phone,
    c.latitude,
    c.longitude,
    NOW(),
    NOW()
FROM clubs c
LEFT JOIN club_branches cb
       ON cb.club_id = c.id
      AND cb.is_primary = TRUE
WHERE c.slug LIKE 'bulk-20260504-%'
  AND cb.id IS NULL;

-- 2) Синхронизируем primary-филиал с полями клуба.
UPDATE club_branches cb
SET
    city = c.city,
    address = c.address,
    contact_phone = c.contact_phone,
    latitude = c.latitude,
    longitude = c.longitude,
    updated_at = NOW()
FROM clubs c
WHERE cb.club_id = c.id
  AND cb.is_primary = TRUE
  AND c.slug LIKE 'bulk-20260504-%';

-- 3) Реальные координаты по клубам (вставляй сюда пары lat/lng).
--    Формат: (city, name, address, lat, lng)
--    ВАЖНО: сопоставление идёт по city+name+address (без учёта регистра и крайних пробелов).
WITH manual_coordinates AS (
    SELECT *
    FROM (VALUES
        ('Петропавловск', 'Сова', 'Улица Ивана Шухова, 33а', 54.9022739::double precision, 69.1399891::double precision),
        ('Петропавловск', 'Сам-Гор', 'Улица Советская, 26', 54.8694731::double precision, 69.1215269::double precision),
        ('Петропавловск', 'Dostar', 'Улица Ульянова, 49', 54.8678693::double precision, 69.1242805::double precision),
        ('Петропавловск', 'IQ Club', 'Улица Аягана Шажимбаева, 85', 54.8824657::double precision, 69.1429603::double precision),
        ('Петропавловск', 'Пирамида', 'Улица Конституции Казахстана, 74', 54.8590690::double precision, 69.1470828::double precision),
        ('Талдыкорган', 'Forever', 'Мукатова улица, 8', 45.0173334::double precision, 78.3881937::double precision),
        ('Талдыкорган', 'Аристократ', 'Улица Акын Сара, 122/136', 45.0084224::double precision, 78.3818107::double precision),
        ('Талдыкорган', 'Nuraidin&K', 'Казахстанская улица, 167', 44.9628023::double precision, 78.4293264::double precision),
        ('Талдыкорган', 'Alladin', 'Улица Н. Алдабергенова, 229', 45.0075692::double precision, 78.3580117::double precision),
        ('Талдыкорган', 'Dana', 'Улица Т. Рустембекова, 142', 44.9966351::double precision, 78.3697812::double precision),
        ('Талдыкорган', 'Ива', 'Микрорайон Гарышкер, 1/1', 45.0036369::double precision, 78.3580949::double precision),
        ('Кокшетау', 'Легенда', 'Улица Талгата Бегельдинова, 80/1', 53.2852054::double precision, 69.3814676::double precision),
        ('Кокшетау', '7-я Луза', 'Проспект Нурсултана Назарбаева, 2д', 53.2946479::double precision, 69.3820754::double precision),
        ('Кокшетау', 'Сармат', 'Улица Еркина Ауельбекова, 139а', 53.2846212::double precision, 69.3949810::double precision),
        ('Кокшетау', 'Старт', 'Улица Мажита Джандильдинова, 102', 53.2818019::double precision, 69.4292799::double precision),
        ('Кокшетау', 'Федерация бильярдного спорта', 'Улица Жамбыла Жабаева, 177', 53.2865000::double precision, 69.3845000::double precision),
        ('Темиртау', 'Abricol', 'Проспект Бауыржана Момышулы, 22/1', 50.0616490::double precision, 72.9780987::double precision),
        ('Темиртау', 'Wellness', 'Улица Караганды, 112', 50.0512717::double precision, 72.9977192::double precision),
        ('Темиртау', 'Свояк', 'Проспект Мира, 2', 50.0510343::double precision, 72.9796590::double precision),
        ('Экибастуз', 'Gentlemen club', 'Бульвар К. Сатпаева, 24/2', 51.7238987::double precision, 75.3147772::double precision),
        ('Экибастуз', 'Бильярдный клуб', '', 51.7275817::double precision, 75.3288511::double precision),
        ('Жезказган', 'Dragon', 'Улица Асылбекова, 32', 47.7958697::double precision, 67.7060178::double precision),
        ('Жезказган', 'Аль-Таир', 'Улица Сарыарка, 4а', 47.7872954::double precision, 67.6840882::double precision),
        ('Туркестан', 'Khan', 'Наурызым улица, 12', 43.3038000::double precision, 68.2742000::double precision),
        ('Туркестан', 'Baron', '160-й квартал, 25/2', 43.2986202::double precision, 68.3400248::double precision),
        ('Туркестан', 'Almaty Billiard Club', 'Микрорайон Жана Кала, 36а', 43.2728449::double precision, 68.3436268::double precision),
        ('Туркестан', 'Demal', 'Улица Жолбарысхан, 1/5', 43.2994960::double precision, 68.2788477::double precision),
        ('Туркестан', 'Lider Cup', 'Проспект Жибек жолы Шауелдира, 4Б', 43.2865304::double precision, 68.2957558::double precision),
        ('Туркестан', 'Luza7 billiard', 'Проспект Жибек жолы Шауелдира, 2', 43.2880520::double precision, 68.2972571::double precision),
        ('Туркестан', 'Vip Billiard', '160-й квартал, 25/3', 43.2986202::double precision, 68.3400248::double precision),
        ('Туркестан', 'Chicago', 'Улица Кенесары, 1/2', 43.3024529::double precision, 68.2247650::double precision),
        ('Туркестан', 'Шавгар', 'Улица Ерубаева, 142', 43.2965000::double precision, 68.3120000::double precision),
        ('Туркестан', 'Moskva', 'Проспект Жибек жолы, 10', 43.3077440::double precision, 68.2977334::double precision),
        ('Туркестан', 'Jamad', 'Улица 10 лет Независимости, 1а', 43.3132492::double precision, 68.2447437::double precision),
        ('Туркестан', 'Alfa', '', NULL::double precision, NULL::double precision),
        ('Туркестан', 'Zabey Bar', 'Тәуке хан проспект, 301', 43.3012163::double precision, 68.2582965::double precision),
        ('Туркестан', 'Magnat', 'Нарбаев улица, 145Б', 43.2988000::double precision, 68.2635000::double precision),
        ('Туркестан', 'Фора', '', NULL::double precision, NULL::double precision),
        ('Туркестан', 'Podval', 'Проспект Жибек жолы Шауелдира, 62', 43.2821368::double precision, 68.2921419::double precision),
        ('Туркестан', 'Хан Али', 'Жарылқапов улица, 194', 43.2980776::double precision, 68.2096827::double precision),
        ('Туркестан', 'Қарабатыр', 'Улица 22 Марта, 1', 43.3062000::double precision, 68.2825000::double precision),
        ('Туркестан', 'Royal city', 'Улица Ерубаева, 223/1', 43.2940000::double precision, 68.3090000::double precision),
        ('Туркестан', 'Бильярдный клуб', 'Улица Мустафы Шокая, 83', 43.2929192::double precision, 68.3330405::double precision),
        ('Туркестан', 'Шаңырақ', 'Улица Нышанова, 6/3', 43.2845000::double precision, 68.2985000::double precision),
        ('Туркестан', 'Ұлы дала', 'Улица Ерубаева, 11', 43.2978000::double precision, 68.3135000::double precision),
        ('Туркестан', 'Бильярдный зал', 'Улица Кожанова, 31', 43.2880000::double precision, 68.3050000::double precision),
        ('Туркестан', 'Naizza lux', 'С. 30 лет Казахстана', 43.2621142::double precision, 68.3967322::double precision),
        ('Туркестан', 'Бильярдный клуб', 'Улица Балахаев, 45Б', 43.2976748::double precision, 68.1959367::double precision),
        ('Туркестан', 'Бильярдный клуб', 'Улица Коркыт Ата, 56', 43.2996698::double precision, 68.3223814::double precision),
        ('Костанай', 'Quantum', 'Улица Дощанова, 137а', 53.0322859::double precision, 63.1135025::double precision),
        ('Костанай', 'Остров', 'Улица Камшат Доненбаевой, 51', 53.2264547::double precision, 63.6001765::double precision),
        ('Костанай', 'Jastar', 'Улица Генерала Арыстанбекова, 21А', 53.1815958::double precision, 63.5955692::double precision),
        ('Костанай', 'Шеффилд', 'Улица Карбышева, 81', 53.1993540::double precision, 63.5885778::double precision),
        ('Костанай', 'Централ', 'Улица Гоголя, 89', 53.2121200::double precision, 63.6262860::double precision),
        ('Костанай', 'Феникс', 'Улица Баймагамбетова, 169', 53.2113588::double precision, 63.6221802::double precision),
        ('Костанай', 'Бар', 'Улица Дмитрия Герасимова, 2В', 53.2217949::double precision, 63.5661002::double precision),
        ('Актау', 'Billiard Time', '17-й микрорайон, 29', 43.6712434::double precision, 51.1712116::double precision),
        ('Актау', 'Diamant', '14-й микрорайон, 50', 43.6518315::double precision, 51.1438643::double precision),
        ('Актау', 'Gentlemen Billiard', '4-й микрорайон, 7', 43.6439949::double precision, 51.1560640::double precision),
        ('Актау', 'Адмирал', '14-й микрорайон, 50', 43.6516262::double precision, 51.1439176::double precision),
        ('Актау', 'Aristo club', '1-й В микрорайон, 12', 43.6345738::double precision, 51.1762326::double precision),
        ('Актау', 'Кок Найза', 'Микрорайон 29А, 17/1', 43.6669424::double precision, 51.1829111::double precision),
        ('Актау', 'Batys Billiard', '14-й микрорайон, 61/2', 43.6524962::double precision, 51.1491986::double precision),
        ('Актау', 'Naizza', 'Микрорайон 6А, 23/5', 43.6445049::double precision, 51.1708297::double precision),
        ('Актау', 'Aisultan', '28-й микрорайон, 59', 43.6690646::double precision, 51.1667528::double precision),
        ('Актау', 'Пик', '29-й микрорайон, 226', 43.6933761::double precision, 51.1597537::double precision),
        ('Актау', 'Акжол', '25-й микрорайон, 5', 43.6396445::double precision, 51.1609778::double precision),
        ('Актау', 'Керемет', 'Промышленная зона 9, 32', 43.6535112::double precision, 51.2300779::double precision),
        ('Актау', 'Emerald', 'Микрорайон 3А, 11а', 43.6355704::double precision, 51.1853754::double precision),
        ('Актау', 'Star', '40-й микрорайон, 2', 43.6741917::double precision, 51.1695570::double precision),
        ('Актау', 'Ак жол 2', 'с. Атамекен, Жилмассив Арман, 390', 43.6640700::double precision, 51.2177865::double precision),
        ('Актау', 'Классик', 'Микрорайон Приморский-1, 1', 43.6758368::double precision, 51.1255267::double precision),
        ('Актау', 'S.B.Y Billiards', 'С. Баскудук', 43.6870160::double precision, 51.2088700::double precision),
        ('Актау', 'Kuat', 'Микрорайон 6А, 23/11', 43.6445049::double precision, 51.1708297::double precision),
        ('Актау', 'Свояк', 'Жанаозен, Улица Актау, 50а', 43.3381034::double precision, 52.8556219::double precision),
        ('Семей', 'BekTas', 'Улица Лебаева, 1Б', 50.3602815::double precision, 80.2673398::double precision),
        ('Семей', 'Tamyr', 'Улица Гагарина, 327', 50.4311079::double precision, 80.2263455::double precision),
        ('Семей', '888', 'Проспект Шакарима, 109', 50.4207887::double precision, 80.2620333::double precision),
        ('Семей', 'Водолей', 'Кешрима Бозтаева улица, 4Б', 50.3878943::double precision, 80.2273653::double precision),
        ('Семей', 'Шаровня', 'Засядко улица, 89', 50.4190302::double precision, 80.2510770::double precision),
        ('Семей', '555', 'Улица Посмакова, 94', 50.4103068::double precision, 80.2620788::double precision),
        ('Семей', 'Фаворит', 'Улица Шугаева, 162/1', 50.4228332::double precision, 80.2436002::double precision),
        ('Семей', 'Барс', 'Улица Чехова, 119/1', 50.4311159::double precision, 80.2672218::double precision),
        ('Семей', 'Пирамида', 'Квартал Б, 3/1', 50.4003010::double precision, 80.2894787::double precision),
        ('Семей', 'Алтын орда', 'Улица Глинки, 15', 50.3987628::double precision, 80.1963185::double precision),
        ('Семей', 'Кел', 'Проспект Шакарима, 38а', 50.4293522::double precision, 80.2654759::double precision),
        ('Кызылорда', 'Black ball', 'Улица Коркыт Ата, 173', 45.4818907::double precision, 64.0880856::double precision),
        ('Кызылорда', 'It`s my dream', 'Улица Тажибаева, 20', 44.8483381::double precision, 65.4943826::double precision),
        ('Кызылорда', 'Start Loft', 'Ходжа Ахмеда Яссави улица, 23', 44.8479024::double precision, 65.5276620::double precision),
        ('Кызылорда', 'Albion', 'Улица Амангельды Иманова, 92 к1', 45.0881685::double precision, 64.0835487::double precision),
        ('Кызылорда', 'Atlas', 'Ходжа Ахмеда Яссави улица, 7', 44.8442097::double precision, 65.5307682::double precision),
        ('Кызылорда', 'Aventador', 'Улица Алихана Бокейхана, 62а', 44.8242836::double precision, 65.5275788::double precision),
        ('Кызылорда', 'Сыр Арасан', 'Улица Абулхаир хана, 77', 46.7985298::double precision, 61.6658359::double precision),
        ('Кызылорда', 'Million', 'Ходжа Ахмеда Яссави улица, ст 87', 44.8470000::double precision, 65.5273000::double precision),
        ('Кызылорда', 'Bex', 'Улица Алихана Бокейхана, ст 44', 44.8205720::double precision, 65.5153631::double precision),
        ('Кызылорда', 'Сатурн', 'Улица Мустафы Шокая, 215', 44.8209757::double precision, 65.5408453::double precision),
        ('Кызылорда', 'Albion Billiard', 'Улица Амангельды Иманова, 92', 44.8247071::double precision, 65.5193152::double precision),
        ('Кызылорда', 'Premium', 'Улица Текей батыра, 14 к1', 44.8048695::double precision, 65.5058916::double precision),
        ('Кызылорда', 'Куаныш', 'Улица Аскара Бекзатхан, 2Б', 44.8250000::double precision, 65.5200000::double precision),
        ('Кызылорда', 'Mergen', 'Проспект Абая, 48/2', 45.6224330::double precision, 63.2931475::double precision),
        ('Кызылорда', 'Morris room', 'Проспект Астана, 58', 44.8201027::double precision, 65.5174965::double precision),
        ('Кызылорда', 'Grand billiard hall', 'Улица Коркыт Ата, 125', 45.4818907::double precision, 64.0880856::double precision),
        ('Кызылорда', 'Bau', '10-я улица, 1Б', 44.8985093::double precision, 65.4747531::double precision),
        ('Кызылорда', 'Billiard club duplet', 'Проспект Нурсултана Назарбаева, 6', 44.7995050::double precision, 65.5237544::double precision),
        ('Кызылорда', 'Акниет', 'Улица Желтоксан, 7', 44.9062177::double precision, 65.5249879::double precision),
        ('Кызылорда', 'Марс', 'Улица Сырбая Мауленова, 29', 44.8357401::double precision, 65.5077030::double precision),
        ('Кызылорда', 'Lion', 'Улица Женис, 131', 44.8103285::double precision, 65.5422370::double precision),
        ('Кызылорда', 'Bratan kebab', 'Улица Ивана Журба, ст 98', 44.8475000::double precision, 65.4720000::double precision),
        ('Кызылорда', 'Банкир', 'Улица Чимкентская, 11', 44.8379859::double precision, 65.4928233::double precision),
        ('Кызылорда', 'Prime', 'Улица Айтеке би, 106', 46.8121090::double precision, 61.6759405::double precision),
        ('Кызылорда', 'BC', 'Улица Кушербаева, 104', 44.8218283::double precision, 65.5292728::double precision),
        ('Кызылорда', 'Gulnur', 'Улица Хасана Бектурганова, 72', 44.8219581::double precision, 65.5138923::double precision),
        ('Кызылорда', 'Nek', 'Пос. Шиели', 44.1760250::double precision, 66.7409590::double precision),
        ('Кызылорда', 'Nomad', 'Пос. Шиели, Улица Даулеткерея, 42', 44.1745000::double precision, 66.7320000::double precision),
        ('Кызылорда', 'Satti', 'Пос. Шиели, Байтурсынова улица, 55', 44.1708673::double precision, 66.7259487::double precision),
        ('Кызылорда', 'Азамат', 'Пос. Шиели, Улица Сейфуллина, 4в', 44.1755000::double precision, 66.7360000::double precision),
        ('Кызылорда', 'Алтын сақа', 'Пос. Шиели, Улица Сейфуллина, 13г', 44.1760000::double precision, 66.7375000::double precision),
        ('Уральск', 'Harat`s Pub', 'Проспект Абая, 1', 51.2141690::double precision, 51.3683293::double precision),
        ('Уральск', 'Habibi', 'Улица Маншук Маметовой, 97', 51.2233312::double precision, 51.3810648::double precision),
        ('Уральск', 'Энергия', 'Улица Ескалиева, 175', 51.2038597::double precision, 51.3674309::double precision),
        ('Уральск', 'Галактика', 'Проспект Абая, 61/1', 51.2225469::double precision, 51.3964319::double precision),
        ('Уральск', 'Turan', 'Улица Тюленина, 49/7', 51.2535515::double precision, 51.4036771::double precision),
        ('Уральск', 'Звезда', 'Улица Ихсанова, 72', 51.2142889::double precision, 51.3827887::double precision),
        ('Усть-Каменогорск', 'Континент', 'Улица Сагадат Нурмагамбетов, 46', 49.9523421::double precision, 82.6191851::double precision),
        ('Усть-Каменогорск', 'Masse', 'Базовая улица, 8 к1', 49.9305972::double precision, 82.6389534::double precision),
        ('Усть-Каменогорск', 'Choka club', 'Улица Антона Чехова, 31 / Улица Протозанова, 35', 49.9479359::double precision, 82.6191483::double precision),
        ('Усть-Каменогорск', 'Brilliant', 'Улица Казахстан, 77/1', 49.9550546::double precision, 82.6323930::double precision),
        ('Усть-Каменогорск', 'Time-out', 'Улица Кокжал Барака, 15/1', 49.8963729::double precision, 82.6091288::double precision),
        ('Усть-Каменогорск', 'Oazis', 'Улица Кабанбай батыра, 41/2', 49.9479668::double precision, 82.6429684::double precision),
        ('Усть-Каменогорск', 'Империя', 'Улица Протозанова, 17', 49.9570900::double precision, 82.6300974::double precision),
        ('Усть-Каменогорск', 'Tемир-Хан GM & БЛ', 'Улица Кокжал Барака, 22а', 49.8895699::double precision, 82.6168356::double precision),
        ('Усть-Каменогорск', 'Бильярдный зал ИП ОҚАН', 'с. Ахмирово, Улица Кайынды, 13/1', 49.9443799::double precision, 82.5267541::double precision),
        ('Атырау', 'PIRAMIDA CLUB', 'Микрорайон Авангард-3, 8а', 47.0941301::double precision, 51.8797113::double precision),
        ('Атырау', 'Royal Palace', '5-я улица, ст44', 47.1000000::double precision, 51.9200000::double precision),
        ('Атырау', 'Piramida', 'Улица Кенжебай Маденов, 5а', 47.0941301::double precision, 51.8797113::double precision),
        ('Атырау', 'CityBrew', 'Адмирал Льва Владимирского улица, 27', 47.1025000::double precision, 51.8935000::double precision),
        ('Атырау', 'Luza', 'Георгия Канцева улица, 18', 47.1062467::double precision, 51.9336150::double precision),
        ('Атырау', 'Delux billiard club', 'Микрорайон Авангард-2, 6а', 47.0966426::double precision, 51.8775032::double precision),
        ('Атырау', 'Бомонд', 'Улица Шукыр Еркинов, 2а', 47.1255201::double precision, 51.9327390::double precision),
        ('Атырау', 'American pool bar', 'Улица Курмангазы, 84Б', 47.0944832::double precision, 51.8704494::double precision),
        ('Атырау', 'The devil advocate', 'Улица Гинаят Абдрахманов, 20', 47.1080000::double precision, 51.9280000::double precision),
        ('Атырау', 'Barakat бильярд', 'Муса Баймуханова улица, 43а', 47.1301268::double precision, 51.9448516::double precision),
        ('Атырау', 'Promenade', 'Улица Толе би, 61Б', 47.1460158::double precision, 51.9575818::double precision),
        ('Тараз', 'Бай-Сұлу', 'Улица Колбасшы Койгельды, 262', 42.8906468::double precision, 71.3654731::double precision),
        ('Тараз', 'Premium Billiard', 'Улица Сыпатай батыра, 8Б', 42.9090343::double precision, 71.4047065::double precision),
        ('Тараз', '08 Billiards', 'Улица Айша биби, 236а', 42.8846672::double precision, 71.3199337::double precision),
        ('Тараз', 'Atlantic spa', 'Улица Акбозова, 27', 42.9087356::double precision, 71.3897740::double precision),
        ('Тараз', 'Сұлтан', 'Улица Бакбергенова, 1', 42.9272020::double precision, 71.3669397::double precision),
        ('Тараз', 'Hamza', 'Улица Казыбек би, 167', 42.8972391::double precision, 71.3637059::double precision),
        ('Тараз', 'Принц', 'Улица Санырак батыра, 53д', 42.8808009::double precision, 71.3310688::double precision),
        ('Тараз', 'Seven', 'Улица Санырак батыра, 11/2', 42.8765000::double precision, 71.3335000::double precision),
        ('Тараз', 'Nomad billiards club', 'Улица Ниеткалиева, 9', 42.9039417::double precision, 71.3618511::double precision),
        ('Тараз', 'Мика', 'Проспект Толе би, 90а', 42.9027936::double precision, 71.3481965::double precision),
        ('Тараз', 'Carambole-Pyramid', 'Жилмассив Телецентр, 14', 42.9193503::double precision, 71.3927690::double precision),
        ('Тараз', 'Aibek', 'Переулок Аль-Фараби, 42а', 42.8885000::double precision, 71.3410000::double precision),
        ('Тараз', 'Altyn orda', 'Улица Желтоксан, 77', 42.8933451::double precision, 71.3689802::double precision),
        ('Тараз', 'Imperiya', 'Микрорайон Самал, 1', 42.8837430::double precision, 71.3428554::double precision),
        ('Тараз', 'Garage Billiard', 'Проспект Жамбыла, 104', 42.9125648::double precision, 71.3696027::double precision),
        ('Тараз', 'Халил', 'Улица Желтоксан, 74', 42.9056957::double precision, 71.3701656::double precision),
        ('Тараз', 'Cosmos', 'Улица Туманбая Молдагалиева, 28', 42.9335000::double precision, 71.3700000::double precision),
        ('Тараз', 'Мафия', 'Улица Капал, 16/7', 42.9074275::double precision, 71.3916710::double precision),
        ('Тараз', 'Shah', 'Улица Аскарова, 186', 42.9416349::double precision, 71.3681805::double precision),
        ('Тараз', 'Shar Nota', 'Улица Комратова, 133', 42.8772269::double precision, 71.3698057::double precision),
        ('Тараз', 'Luza', 'Улица Кошеней, 66', 42.9088418::double precision, 71.3977690::double precision),
        ('Тараз', 'Start billiard', 'Улица Кулжабаева, 2Б', 42.9050210::double precision, 71.3994581::double precision),
        ('Тараз', 'Spin', 'Улица Колбасшы Койгельды, 17', 42.9053283::double precision, 71.3669975::double precision),
        ('Тараз', 'Ballers', 'Улица Айша биби, 1Б', 42.8591687::double precision, 71.3399717::double precision),
        ('Тараз', 'Каретный двор', 'Улица Сенкибая, 39', 42.9221441::double precision, 71.3999633::double precision),
        ('Тараз', 'Adal', 'Микрорайон Каратау, 44а', 42.8948568::double precision, 71.3419475::double precision),
        ('Тараз', 'Академия', 'Улица Аккозиева, 122', 42.8929768::double precision, 71.4003204::double precision),
        ('Тараз', '255', 'Улица Аскарова, 255', 42.9426211::double precision, 71.3688125::double precision),
        ('Тараз', 'Қайнар', 'Улица Аскарова, 277Б', 42.9400195::double precision, 71.3786594::double precision),
        ('Тараз', 'Нұрмир', 'Мангилик Ел улица, 1в', 42.9245629::double precision, 71.3725001::double precision),
        ('Тараз', 'Арзу', 'Улица Чехова, 12', 42.9123972::double precision, 71.3503763::double precision),
        ('Тараз', 'Zhualy', 'Улица Тауке хана, 14/16а', 42.8948184::double precision, 71.3228435::double precision),
        ('Тараз', 'Бильярдный зал', 'Улица Сатпаева, 9а/1', 42.9151411::double precision, 71.3879527::double precision),
        ('Тараз', 'Almaz', 'Улица Жусипа Баласагуна, 10', 42.9212495::double precision, 71.3802250::double precision),
        ('Караганда', 'Олимп', 'Улица Ермекова, 100', 49.7832228::double precision, 73.0782870::double precision),
        ('Караганда', 'Harat`s Irish Pub', 'Проспект Нуркена Абдирова, 19', 49.8045784::double precision, 73.1004091::double precision),
        ('Караганда', 'Max time', 'Проспект Строителей, 35', 49.7799549::double precision, 73.1315935::double precision),
        ('Караганда', '7 не 8', 'Улица Космонавтов, 150', 49.8004352::double precision, 73.1218518::double precision),
        ('Караганда', 'Residenz', 'Проспект Бухар-жырау, 54Б / Улица Язева, 11', 49.7724348::double precision, 73.1322939::double precision),
        ('Караганда', 'Әлем', 'Улица Муканова, 17а', 49.7681092::double precision, 73.1393428::double precision),
        ('Караганда', 'Достар', 'Проспект Шахтёров, 2/1', 49.7739603::double precision, 73.1260884::double precision),
        ('Караганда', 'Свояк', 'Проспект Бухар-жырау, ст46/1', 49.8051684::double precision, 73.0874574::double precision),
        ('Караганда', 'Альфа', 'Улица Аманжолова, 29/2', 49.8046619::double precision, 73.0676328::double precision),
        ('Караганда', 'Aziat', 'Улица Ермекова, 118/2', 49.7836100::double precision, 73.0636035::double precision),
        ('Караганда', 'Go Bar', 'Улица Сатыбалдина, 7/4', 49.7753133::double precision, 73.1455598::double precision),
        ('Караганда', 'Ronnie', 'Улица Высоковольтная, 2Б / Улица Космонавтов, 1а/10', 49.7956974::double precision, 73.1158625::double precision),
        ('Караганда', '999', 'Улица Гапеева, 17/3', 49.7643757::double precision, 73.1574384::double precision),
        ('Караганда', 'Yamakasi', 'Улица Бытовая, 18/2', 49.7787908::double precision, 73.0887235::double precision),
        ('Караганда', 'Camelot', '15-й микрорайон, 27/2', 49.8952883::double precision, 73.1955097::double precision),
        ('Караганда', 'Qalqan Semser 09', 'Проспект Республики, 47/1', 49.7686788::double precision, 73.1594105::double precision),
        ('Караганда', 'Ак жол', 'Улица Штурманская, 21', 49.8128435::double precision, 73.1415506::double precision),
        ('Актобе', 'Бильярдный клуб', 'Трасса Актобе-Орск, 43/2', 50.3981754::double precision, 57.4187354::double precision),
        ('Актобе', 'Game city park', '2-й микрорайон, 28', 50.2988082::double precision, 57.1670798::double precision),
        ('Актобе', 'Амстердам', 'Проспект Абилкайыр-хана, 86в', 50.2859948::double precision, 57.1815684::double precision),
        ('Актобе', 'Shymkent', 'Проспект Санкибай батыра, 39а', 50.3050157::double precision, 57.1326784::double precision),
        ('Актобе', 'Кулагер', 'Проспект Алии Молдагуловой, 58Б', 50.2846788::double precision, 57.1379712::double precision),
        ('Актобе', 'Емшан', 'Проспект Санкибай батыра, 22', 50.2955803::double precision, 57.1370111::double precision),
        ('Актобе', '555', 'Улица Акимжанова, 127', 50.3023471::double precision, 57.2063750::double precision),
        ('Актобе', 'Metro game center', 'Улица Сактагана Баишева, 7', 50.2846062::double precision, 57.1321026::double precision),
        ('Актобе', 'Royal', 'Улица Аз Наурыз, 4', 50.2898629::double precision, 57.1975883::double precision),
        ('Актобе', 'Bono bowling', 'Проспект Санкибай батыра, 14/1', 50.3021224::double precision, 57.1343687::double precision),
        ('Актобе', 'Kings Club Billiards', 'Проспект Алии Молдагуловой, 44', 50.2864119::double precision, 57.1462675::double precision),
        ('Актобе', 'Дуплет', 'Проспект Алии Молдагуловой, 56г', 50.2922786::double precision, 57.1684930::double precision),
        ('Актобе', 'Mr.Billiards_04', 'Улица Арынова, 31', 50.2658354::double precision, 57.2142730::double precision),
        ('Актобе', 'Master Billiard', 'Улица Абыл Таракулы, 12', 50.2874935::double precision, 57.1237867::double precision),
        ('Актобе', 'King of bowling', 'Улица Кулымбетова, 152а', 50.3039060::double precision, 57.2153901::double precision),
        ('Актобе', 'The gentlemen’s', 'Улица Акимжанова, 127а', 50.2975617::double precision, 57.2065678::double precision),
        ('Актобе', 'Нур', 'Улица Газизы Жубановой, 56', 50.2849379::double precision, 57.1790012::double precision),
        ('Актобе', 'Алтын Орман', '(Кандыагаш) Проспект Тауелсиздик, 10', 49.4718361::double precision, 57.4224647::double precision),
        ('Шымкент', 'Shapagat', '178-й квартал, 12', 42.3424726::double precision, 69.6828806::double precision),
        ('Шымкент', 'Namys', 'Улица Жибек жолы, 100', 42.3389891::double precision, 69.6614602::double precision),
        ('Шымкент', 'Start billiard', 'Улица Аргынбекова, 4242А', 42.3612592::double precision, 69.6084041::double precision),
        ('Шымкент', 'LiveRPool', 'Улица Рыскулова, 58', 42.3475330::double precision, 69.5993531::double precision),
        ('Астана', 'Zodiak', 'Улица Кажымукан, 3', 51.1625000::double precision, 71.4410000::double precision),
        ('Астана', 'Зейд', 'Улица Агыбай батыра, 101', 51.1633809::double precision, 71.4423442::double precision),
        ('Астана', 'Дуплет', 'Проспект Бауыржан Момышулы, 2/7', 51.1345360::double precision, 71.4632963::double precision),
        ('Астана', 'Aramit', 'Кабанбай батыр проспект, 51/1', 51.0998511::double precision, 71.4042878::double precision),
        ('Астана', 'Asad', 'Улица Алексея Петрова, 21/1', 51.1504954::double precision, 71.4730238::double precision),
        ('Астана', 'V8 / Vector', 'Проспект Бауыржан Момышулы, 2а', 51.1312868::double precision, 71.4599531::double precision),
        ('Астана', 'АЗиЯ', 'Улица Сакена Сейфуллина, 1', 51.1690689::double precision, 71.3994771::double precision),
        ('Астана', 'Мерген', 'Улица Сыганак, 39/1', 51.1250029::double precision, 71.4267888::double precision),
        ('Астана', 'Асау', 'Улица Максут Нарикбаев, 10', 51.1450860::double precision, 71.3839450::double precision),
        ('Астана', 'Gladiator', 'Улица А 91, 12', 51.1396332::double precision, 71.3795184::double precision),
        ('Астана', 'Classic', 'Проспект Туран, 34Б', 51.1230657::double precision, 71.4057931::double precision),
        ('Астана', 'RizaBall', 'Проспект Бауыржан Момышулы, 12', 51.1393818::double precision, 71.4788204::double precision),
        ('Астана', 'Lehmann', 'Улица Кайым Мухамедханов, 4/1', 51.1455027::double precision, 71.3560026::double precision),
        ('Астана', 'Billiard House', 'Улица Сыганак, 14', 51.1296425::double precision, 71.3746608::double precision),
        ('Астана', 'Shara', 'Улица Балкантау, 68/1', 51.1339778::double precision, 71.4947165::double precision),
        ('Астана', 'Sky Luxe Hotel', 'Проспект Женис, 43', 51.1781711::double precision, 71.4095243::double precision),
        ('Астана', 'Kemel', 'Улица Каныш Сатпаев, 25', 51.1414630::double precision, 71.4745866::double precision),
        ('Астана', 'Dostar', 'Проспект Абая, 15', 51.1666784::double precision, 71.4082105::double precision),
        ('Астана', 'Хан', 'Улица Е-876, 6', 51.1398000::double precision, 71.3796500::double precision),
        ('Астана', 'Shubar', 'Улица Сейиткали Мендешев, 24', 51.1408693::double precision, 71.4203626::double precision),
        ('Астана', 'Берекет', 'Улица Кордай, 37а', 51.1393011::double precision, 71.4992977::double precision),
        ('Астана', 'Ботагоз', 'Улица Сыганак, 54', 51.1239708::double precision, 71.4207171::double precision),
        ('Астана', 'Svoy', 'Улица Ахмета Жубанова, 22', 51.1672619::double precision, 71.4646573::double precision),
        ('Астана', 'Start', 'Шоссе Коргалжын, 20', 51.1496090::double precision, 71.3651513::double precision),
        ('Астана', '16/25', 'Проспект Улы Дала, 58/1', 51.0957664::double precision, 71.4137227::double precision),
        ('Астана', 'Аризона', 'Улица Алексея Петрова, 19', 51.1498082::double precision, 71.4723459::double precision),
        ('Астана', '222', 'Улица Габит Мусрепов, 4/1 | Улица Беимбет Майлин, 35 | Улица Орхон, 61', 51.1512858::double precision, 71.5008295::double precision),
        ('Астана', 'Legendabillyard', 'Улица Кордай, 97', 51.1270000::double precision, 71.5095000::double precision),
        ('Астана', 'Goodman`s', 'Амангельды Иманова улица, 47/1', 51.1608890::double precision, 71.4596586::double precision),
        ('Астана', 'Zakat', 'Улица Аркайым, 2', 51.1444375::double precision, 71.5010270::double precision),
        ('Астана', '08', 'Проспект Нургиса Тлендиева, 229', 51.1794975::double precision, 71.3712943::double precision),
        ('Астана', 'Шеф', 'Улица Шакена Айманова, 2', 51.1727347::double precision, 71.4308522::double precision),
        ('Астана', 'Бильярд 46/10', 'Проспект Тауелсиздик, 46/10', 51.1320041::double precision, 71.4709755::double precision),
        ('Астана', 'Бек', 'Улица Ахмет Байтурсынулы, 33', 51.1219866::double precision, 71.4900707::double precision),
        ('Астана', 'Алтын шар', 'Кабанбай батыр проспект, 42', 51.1194056::double precision, 71.4140073::double precision),
        ('Астана', 'H-club', 'Улица Бейбитшилик, 54а', 51.1843543::double precision, 71.4179002::double precision),
        ('Астана', 'Highvill', 'Кабанбай батыр проспект, 43 блок B', 51.1144140::double precision, 71.4094095::double precision),
        ('Астана', 'Baseke', 'Улица Чингиз Айтматов, 46', 51.1516793::double precision, 71.3714904::double precision),
        ('Астана', 'Московский клуб', 'Улица Мухтара Ауэзова, 39', 51.1796658::double precision, 71.4205462::double precision),
        ('Астана', 'Elbrus', 'Улица Жумекен Нажимеденов, 39', 51.1120000::double precision, 71.5285000::double precision),
        ('Астана', 'Vip Volk', 'Улица Аксу-Аюлы, 14 | Улица Григория Потанина, 6/2', 51.1583802::double precision, 71.4425289::double precision),
        ('Астана', 'Монарх', 'Проспект Шакарим Кудайбердыулы, 7', 51.1601441::double precision, 71.4908035::double precision),
        ('Астана', '013', 'Проспект Женис, 67', 51.1856886::double precision, 71.4076737::double precision),
        ('Астана', '7 Луза', 'Улица Габит Мусрепов, 14/2', 51.1537677::double precision, 71.5020763::double precision),
        ('Астана', 'Айтолкын', 'Улица Габит Мусрепов, 4/1', 51.1513200::double precision, 71.5008600::double precision),
        ('Астана', 'Rainbow', 'Проспект Магжана Жумабаева, 32/4', 51.1392719::double precision, 71.4908400::double precision),
        ('Астана', 'Визит', 'Проспект Абылай хана, 7/1', 51.1608652::double precision, 71.4748583::double precision),
        ('Астана', 'Prime', 'Улица Сарайшык, 5п', 51.1364242::double precision, 71.4236399::double precision),
        ('Астана', 'H_billiards', 'Улица Желтоксан, 2т | Проспект Мангилик Ел, 55/1', 51.1621748::double precision, 71.4196760::double precision),
        ('Астана', 'Әнші', 'Улица Исатай батыр, 36', 51.1247150::double precision, 71.2561925::double precision),
        ('Астана', 'Dos', 'Улица Кенесары, 52', 51.1665452::double precision, 71.4409173::double precision),
        ('Астана', 'Бильярдный клуб №1', 'Проспект Республики, 42/1', 51.1759082::double precision, 71.4254530::double precision),
        ('Астана', 'Doda', 'Улица Ахмет Байтурсынулы, 49', 51.1177393::double precision, 71.5191002::double precision),
        ('Астана', 'K2', 'Проспект Ракымжан Кошкарбаев, 34', 51.1274450::double precision, 71.4772141::double precision),
        ('Астана', 'Корона', 'Улица Ахмет Байтурсынулы, 33/2', 51.1224859::double precision, 71.4930073::double precision),
        ('Астана', 'Серілік', 'Улица Жумекен Нажимеденов, 62', 51.1120000::double precision, 71.5285000::double precision),
        ('Астана', 'Фабрика Classic', 'Улица Куйши Дина, 16/1', 51.1465105::double precision, 71.4738386::double precision),
        ('Астана', '8-ka', 'Проспект Ракымжан Кошкарбаев, 46/2', 51.1260000::double precision, 71.4795000::double precision),
        ('Алматы', 'Москва', 'Микрорайон Мамыр-4, 100Б', 43.2157252::double precision, 76.8470858::double precision),
        ('Алматы', 'Ливерпуль', 'Улица Ришата и Муслима Абдуллиных, 70 | Улица Ауэзова, 3/1', 43.2530649::double precision, 76.9606693::double precision),
        ('Алматы', 'Закати&Накати', 'Микрорайон Мамыр-4, 1а/2', 43.2016398::double precision, 76.8419806::double precision),
        ('Алматы', 'Naizza', 'Микрорайон Айнабулак-3, 100а/2 | Улица Розыбакиева, 166Б | ЖК Alma City, улица Жунисова, 14/5', 43.2322720::double precision, 76.8914676::double precision),
        ('Алматы', 'Status', 'Микрорайон Аксай-1а, 15', 43.2400396::double precision, 76.8285882::double precision),
        ('Алматы', 'Dad Pool / Дад', 'Улица Толе би, 128 | Улица Емцова, 12/1', 43.2522922::double precision, 76.9158429::double precision),
        ('Алматы', 'Stanley`s pool bar', 'Улица Гоголя, 44-51', 43.2584859::double precision, 76.9242858::double precision),
        ('Алматы', 'Alatau / Гранд Алатау', 'Проспект Суюнбая, 2 к6 | Улица Саги Ашимова, 206а', 43.2647444::double precision, 76.7990679::double precision),
        ('Алматы', 'Start-8', 'Микрорайон Астана, 10/1', 43.2351654::double precision, 76.8312424::double precision),
        ('Алматы', 'Speak Easy Billiards & Bar', 'Улица Жарокова, 290', 43.2048265::double precision, 76.9045614::double precision),
        ('Алматы', 'Victoria', 'Улица Утеген батыра, 90', 43.2389000::double precision, 76.8897000::double precision),
        ('Алматы', 'Cosa Nostra', 'Улица Байтурсынова, 113', 43.2377815::double precision, 76.9271007::double precision),
        ('Алматы', 'Grand', 'Улица Казыбек би, 2', 43.2575824::double precision, 76.9640606::double precision),
        ('Алматы', 'Мята Lounge Massaget', 'Улица Махамбет Утемисова, 67', 43.3197939::double precision, 76.8815062::double precision),
        ('Алматы', 'Метро', 'Ораза Жандосова улица, 2Б', 43.2382112::double precision, 76.9148685::double precision),
        ('Алматы', 'Bastau', 'Улица Шагабутдинова, 109а', 43.2578652::double precision, 76.9198343::double precision),
        ('Алматы', '707', 'Улица Толе би, 301Б', 43.2425102::double precision, 76.8428967::double precision),
        ('Алматы', 'GabEr', 'Проспект Турара Рыскулова, 143в', 43.2521104::double precision, 76.8381058::double precision),
        ('Алматы', 'Комок', 'Проспект Достык, 132Б', 43.2364272::double precision, 76.9581981::double precision),
        ('Алматы', 'Billiard', 'Проспект Сейфуллина, 51/20', 43.2745531::double precision, 76.9305170::double precision),
        ('Алматы', 'Талисман', 'Улица Калдаякова, 17', 43.2621625::double precision, 76.9574840::double precision),
        ('Алматы', 'Хмельница', 'Улица Карасай батыра, 193', 43.2484372::double precision, 76.8992175::double precision),
        ('Алматы', 'Billiard Time', 'Микрорайон Мамыр-4, 197а', 43.2157252::double precision, 76.8470858::double precision),
        ('Алматы', 'Chimba Club', 'Проспект Дулати, 62', 43.1869171::double precision, 76.8892459::double precision),
        ('Алматы', 'Premium', 'Проспект Серкебаева, 146/2', 43.2012517::double precision, 76.8996848::double precision),
        ('Алматы', 'Парасат', 'Микрорайон Аксай-4, 112', 43.2308776::double precision, 76.8413350::double precision),
        ('Алматы', 'Play Win', 'Улица Розыбакиева, 181Б', 43.2140075::double precision, 76.8923070::double precision),
        ('Алматы', 'Hunter', 'Улица Остроумова, 2в', 43.3840139::double precision, 76.9827515::double precision),
        ('Алматы', 'Era Billiard', 'Санаторий Алматы территория, 1а', 43.2008933::double precision, 76.9385983::double precision),
        ('Алматы', 'Медина', 'Улица Яссауи, 2в', 43.2004722::double precision, 76.8407380::double precision),
        ('Алматы', 'Namys billiards', 'Улица Латифа Хамиди, 1 стр', 43.2653104::double precision, 76.9609302::double precision),
        ('Алматы', 'American Pie Bar & Москва', 'Улица Ришата и Муслима Абдуллиных, 50', 43.2563963::double precision, 76.9605416::double precision),
        ('Алматы', 'Место встречи', 'Проспект Гагарина, 41', 43.2449038::double precision, 76.8932503::double precision),
        ('Алматы', 'Fenix', 'Улица Пятницкого, 15/16', 43.2121294::double precision, 76.8751462::double precision),
        ('Алматы', 'Жасмин', 'Улица Карасай батыра, 156а', 43.2475952::double precision, 76.9043741::double precision),
        ('Алматы', 'Пирамида', '8-й микрорайон, 26а', 43.2280988::double precision, 76.8738742::double precision),
        ('Алматы', 'Corona', 'Улица Жубанова, 20а', 43.2316527::double precision, 76.8347802::double precision),
        ('Алматы', 'Свой Чужой', 'Улица Яссауи, 66а', 43.2247051::double precision, 76.8278139::double precision),
        ('Алматы', 'Нап', 'Улица 2-я Вишневского, 3', 43.2190069::double precision, 76.8803668::double precision),
        ('Алматы', 'Дуплет', 'Проспект Абая, 143', 43.2393207::double precision, 76.8933654::double precision),
        ('Алматы', 'Diamond', 'Улица Ильяса Жансугурова, 350', 43.3201875::double precision, 76.9304610::double precision),
        ('Алматы', 'Колизей', 'Микрорайон Астана, 4', 43.2345000::double precision, 76.8308000::double precision),
        ('Алматы', 'Altyn saqa', 'Микрорайон Алмас, 71', 43.2050627::double precision, 76.8460227::double precision),
        ('Алматы', 'Maximum', 'Улица Катаева, 190', 43.2255527::double precision, 76.8929805::double precision),
        ('Алматы', 'Bazza', 'Проспект Сейфуллина, 404', 43.2674818::double precision, 76.9322160::double precision),
        ('Алматы', '21 век', 'Улица Ильяса Жансугурова, 258', 43.3078972::double precision, 76.9299289::double precision),
        ('Алматы', 'Turkish Billiard', 'Улица Кунаева, 38', 43.2649685::double precision, 76.9483550::double precision),
        ('Алматы', 'Карамболь', 'Микрорайон Аксай-4, 70в', 43.2256952::double precision, 76.8398051::double precision),
        ('Алматы', 'Ilnarus / Ильнарус', 'Улица Ильяса Жансугурова, 122 | Микрорайон Кокмайса, 27в', 43.2886933::double precision, 76.9368440::double precision),
        ('Алматы', 'Khan Plaza', 'Улица Акан Серы, 165/1', 43.3085910::double precision, 76.9437302::double precision),
        ('Алматы', 'БК', 'Улица Тауке хана, 200', 43.2093452::double precision, 76.8372479::double precision),
        ('Алматы', 'Q-Ball', 'Улица Толе би, 285г', 43.2443068::double precision, 76.8499048::double precision),
        ('Алматы', 'Биток', 'Улица Туркебаева, 86', 43.2506964::double precision, 76.8788445::double precision),
        ('Алматы', 'Alma city', 'Улица Жунисова, 14/19', 43.2255190::double precision, 76.7869470::double precision),
        ('Алматы', '999', 'Микрорайон Калкаман-2, 8/3', 43.2107503::double precision, 76.8110159::double precision),
        ('Алматы', 'Люмина', 'Улица Каныша Сатпаева, 90/30', 43.2324575::double precision, 76.8740900::double precision),
        ('Алматы', 'К2', 'Микрорайон 13-й Военный городок, 21Б', 43.3763716::double precision, 76.9914797::double precision),
        ('Алматы', 'Joker Billiards Club', 'Улица Фаризы Онгарсыновой, 189', 43.2965144::double precision, 76.8041472::double precision),
        ('Алматы', 'SkySport', 'Микрорайон Айнабулак-4, 172а', 43.3225507::double precision, 76.9146493::double precision),
        ('Алматы', 'Эмир', 'Микрорайон Кокмайса, 27в/2', 43.3055958::double precision, 76.8990188::double precision),
        ('Алматы', 'Trick shot', 'Улица Аспандиярова, 75 | Улица Аккайын, 2', 43.2207239::double precision, 76.8159278::double precision),
        ('Алматы', 'Mahinur', 'Бурундайская улица, 39', 43.3439188::double precision, 76.9328190::double precision),
        ('Алматы', 'TM', 'Сарыбулак улица, 10', 43.3215000::double precision, 76.9315000::double precision),
        ('Алматы', 'Republic', 'Улица Толе би, 182', 43.2512170::double precision, 76.8982347::double precision),
        ('Алматы', 'Бильярд на Поддубного', 'Улица Поддубного, 119', 43.3440628::double precision, 76.9915352::double precision),
        ('Алматы', 'Royal', 'Улица Жапсарбаева, 68', 43.3220516::double precision, 76.8974117::double precision),
        ('Алматы', 'Lider', 'Улица Мадениет, 59/1', 43.3410950::double precision, 76.8141250::double precision),
        ('Алматы', 'Aibulan', 'Улица Айналмалы, 8Б', 43.2412717::double precision, 76.7934055::double precision),
        ('Алматы', '147 billiards', 'с. Иргели, Улица Асыл Арман, 14', 43.2302913::double precision, 76.7521663::double precision),
        ('Алматы', 'Time Out', 'Микрорайон Саялы, 34', 43.3080322::double precision, 76.8396943::double precision),
        ('Алматы', 'Smart', 'Микрорайон Шугыла, 340/35 к14', 43.2153051::double precision, 76.7915968::double precision),
        ('Алматы', 'Достар', 'Геологов улица, 1Б', 43.3530867::double precision, 76.9264014::double precision),
        ('Алматы', 'Своячок', 'Гёте улица, 416Б', 43.3367516::double precision, 76.9695227::double precision),
        ('Алматы', 'Нур', 'Улица Маметовой, 27', 43.2938008::double precision, 76.8861098::double precision),
        ('Алматы', 'Восточный Рай', 'Улица Галилея, 2/3', 43.2661124::double precision, 76.9082373::double precision),
        ('Алматы', 'Green Hall', 'Улица Герцена, 93а', 43.2938029::double precision, 76.9569899::double precision),
        ('Алматы', 'S.B.Y', 'Микрорайон Айнабулак-4, 172а', 43.3225507::double precision, 76.9146493::double precision),
        ('Алматы', 'Dos', 'Улица Аскар Сулейменов, 32', 43.2090178::double precision, 76.8791135::double precision),
        ('Алматы', 'Достык', 'Микрорайон Шугыла, 340/3 к8', 43.2079851::double precision, 76.7866423::double precision),
        ('Алматы', 'Narat', 'Улица Сухамбаева, 2/1', 43.2461977::double precision, 76.8188017::double precision),
        ('Алматы', 'У Хаджи брата', 'Улица Жубанова, 20а', 43.2316527::double precision, 76.8347802::double precision),
        ('Алматы', 'Zhadra4', 'Кульджинский тракт, 1554', 43.3239928::double precision, 77.0291671::double precision),
        ('Кентау', 'Start', 'Өмірбеков улица, 3', 43.5165919::double precision, 68.4996044::double precision),
        ('Кентау', 'Исма', 'Улица Момышулы, 50Б', 43.5119822::double precision, 68.5049309::double precision),
        ('Балхаш', 'Jeti Juldyz', 'Микрорайон Сабитовой, 15/1', 46.8508436::double precision, 74.9788894::double precision),
        ('Балхаш', 'Black billiards', 'Улица Желтоксан, 7/1', 46.8351135::double precision, 74.9865299::double precision),
        ('Балхаш', 'Start_time_club', 'Улица Василия Спицына, 16', 46.8341286::double precision, 74.9981801::double precision),
        ('Арыс', 'Villa', 'Улица Ергобек, 109в', 42.4312442::double precision, 68.8083561::double precision),
        ('Арыс', 'ViP', 'Улица Азизаева, 1/11', 42.4305000::double precision, 68.8078000::double precision),
        ('Арыс', 'Bula', 'Улица Сирлибек Баижанова, 43', 42.4209956::double precision, 68.7972595::double precision),
        ('Арыс', 'Жанна', 'Улица Жусипбек Аймаутова, 26', 42.4225000::double precision, 68.7985000::double precision),
        ('Сатпаев', 'Daryn', 'Улица Ердена, 174', 47.9144142::double precision, 67.5300848::double precision),
        ('Аксу', 'Keremet', 'с. Карасу, Улица Жибек жолы, 1В', 52.1250000::double precision, 76.8720000::double precision),
        ('Аксу', 'Жан', 'с. Аксу, Улы Жибек Жолы проспект, 205/3', 52.0780000::double precision, 76.9020000::double precision),
        ('Аксу', 'Davran ata 013', 'с. Аксу, Проспект Астана, 111Б', 52.0845000::double precision, 76.8950000::double precision),
        ('Аксу', 'Бильярдный клуб', 'с. Аксу, Улица Курылысшы, 5', 52.0820000::double precision, 76.8980000::double precision),
        ('Аксу', 'Бильярдный клуб', 'с. Аксу, Улица Шокана Уалиханова, 105/1', 52.0865000::double precision, 76.8915000::double precision),
        ('Аксу', 'Бильярдный клуб', 'с. Аксу, Шаймерденова улица, 19а', 52.0815000::double precision, 76.8965000::double precision),
        ('Аксу', 'Бильярдный клуб', 'Аксу (Павл. обл), Улица Донентаева, 17В', 52.0880000::double precision, 76.8940000::double precision),
        ('Конаев (Капчагай)', 'Дархан', '1-й микрорайон, 45Б', 43.8318638::double precision, 77.0698063::double precision),
        ('Конаев (Капчагай)', 'Свояк', 'Улица Достык, 4', 43.8522404::double precision, 77.0580703::double precision),
        ('Каскелен', 'Sensei', 'Каражанова улица, 1а', 43.2010000::double precision, 76.6350000::double precision),
        ('Каскелен', 'Royal', 'Улица Абен Омерали, 69/1', 43.2030000::double precision, 76.6400000::double precision),
        ('Каскелен', 'Батя', 'Проспект Абылай хана, 22', 43.2026112::double precision, 76.6544959::double precision),
        ('Каскелен', 'Baiterek', 'Улица Толе би, 42а', 43.2013275::double precision, 76.6230034::double precision),
        ('Каскелен', 'Бамбарбия Кергуду', 'с. Долан, Алматы-Бишкек трасса, 25а', 43.1900000::double precision, 76.6850000::double precision),
        ('Каскелен', '888', 'Проспект Абылай хана, 186Б', 43.2053196::double precision, 76.6052225::double precision),
        ('Каскелен', 'Bilardo', 'Улица Конаева, 8', 43.2040000::double precision, 76.6150000::double precision),
        ('Каскелен', 'Бильярдный клуб', 'Проспект Абылай хана, 198а/1', 43.2064718::double precision, 76.5977752::double precision),
        ('Каскелен', 'Бильярдный клуб', 'Проспект Абылай хана, 66д', 43.2004926::double precision, 76.6322880::double precision),
        ('Каскелен', 'Бильярдный клуб', 'Проспект Абылай хана, 331а', 43.2058561::double precision, 76.5987118::double precision),
        ('Каскелен', 'Ser', 'Улица Учетный квартал 203, 8691а', 43.1980000::double precision, 76.6250000::double precision),
        ('Кульсары', 'Чужой', '', 46.9621483::double precision, 54.0129176::double precision),
        ('Риддер', 'Хан Тенгри', '4-й микрорайон, 39/1', 50.3254844::double precision, 83.5024544::double precision)
    ) AS t(city, name, address, lat, lng)
),
resolved_targets AS (
    WITH manual_coordinates_filtered AS (
        SELECT mc.city, mc.name, mc.address, mc.lat, mc.lng
        FROM manual_coordinates mc
        JOIN (
            SELECT
                city,
                lat,
                lng,
                COUNT(*) AS rows_per_point,
                COUNT(DISTINCT NULLIF(trim(address), '')) AS distinct_addresses_per_point
            FROM manual_coordinates
            GROUP BY city, lat, lng
        ) p
          ON p.city = mc.city
         AND p.lat = mc.lat
         AND p.lng = mc.lng
        WHERE NOT (
            p.rows_per_point >= 5
            AND p.distinct_addresses_per_point >= 5
        )
    )
    SELECT
        c.id AS club_id,
        mc.lat,
        mc.lng
    FROM clubs c
    JOIN manual_coordinates_filtered mc
      ON lower(trim(c.city)) = lower(trim(mc.city))
     AND lower(trim(c.name)) = lower(trim(mc.name))
     AND lower(trim(c.address)) = lower(trim(mc.address))
    WHERE c.slug LIKE 'bulk-20260504-%'
      AND mc.lat IS NOT NULL
      AND mc.lng IS NOT NULL
)
UPDATE club_branches cb
SET
    latitude = rt.lat,
    longitude = rt.lng,
    updated_at = NOW()
FROM resolved_targets rt
WHERE cb.club_id = rt.club_id
  AND cb.is_primary = TRUE;

-- 4) Протягиваем координаты из primary-филиала обратно в clubs для консистентности.
UPDATE clubs c
SET
    latitude = cb.latitude,
    longitude = cb.longitude,
    updated_at = NOW()
FROM club_branches cb
WHERE cb.club_id = c.id
  AND cb.is_primary = TRUE
  AND c.slug LIKE 'bulk-20260504-%'
  AND (c.latitude IS DISTINCT FROM cb.latitude OR c.longitude IS DISTINCT FROM cb.longitude);