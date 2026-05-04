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

