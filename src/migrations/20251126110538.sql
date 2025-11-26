-- Create "languages" table
CREATE TABLE "languages" (
  "id" bigserial NOT NULL,
  "created_at" timestamptz NULL,
  "updated_at" timestamptz NULL,
  "deleted_at" timestamptz NULL,
  "name" text NULL,
  PRIMARY KEY ("id")
);
-- Create index "idx_languages_deleted_at" to table: "languages"
CREATE INDEX "idx_languages_deleted_at" ON "languages" ("deleted_at");
-- Create "user_languages" table
CREATE TABLE "user_languages" (
  "customer_id" bigint NOT NULL,
  "language_id" bigint NOT NULL,
  PRIMARY KEY ("customer_id", "language_id"),
  CONSTRAINT "fk_user_languages_customer" FOREIGN KEY ("customer_id") REFERENCES "customers" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "fk_user_languages_language" FOREIGN KEY ("language_id") REFERENCES "languages" ("id") ON UPDATE NO ACTION ON DELETE NO ACTION
);
