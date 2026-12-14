-- 00004_feedback.sql: tombol feedback (sinyal validasi PoC, PLAN §8).
-- Tidak terikat user: hanya client (hash IP dari web, untuk batas harian), halaman, bahasa,
-- penilaian, dan isi pesan. Tidak ada email, nama, atau IP mentah.

-- +goose Up
CREATE SCHEMA feedback;
CREATE TABLE feedback.messages (
  id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  created_at timestamptz NOT NULL DEFAULT now(),
  day        date NOT NULL,
  client     text NOT NULL DEFAULT '' CHECK (length(client) <= 64),
  page       text NOT NULL CHECK (length(page) BETWEEN 1 AND 200),
  locale     text NOT NULL CHECK (locale IN ('id', 'en')),
  sentiment  smallint NOT NULL CHECK (sentiment IN (-1, 0, 1)),
  message    text NOT NULL CHECK (char_length(message) <= 1000),
  -- Feedback kosong tidak berguna: minimal ada penilaian atau pesan.
  CHECK (sentiment <> 0 OR length(btrim(message)) > 0)
);
CREATE INDEX messages_day_client ON feedback.messages (day, client);

-- +goose Down
DROP SCHEMA feedback CASCADE;
