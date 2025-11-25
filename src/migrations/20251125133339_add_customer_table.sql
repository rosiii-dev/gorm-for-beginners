-- Create "addresses" table
CREATE TABLE "addresses" (
  "country" character varying(100) NULL,
  "city" character varying(100) NULL,
  "phone" character varying(11) NULL
);
-- Create "customers" table
CREATE TABLE "customers" (
  "id" bigserial NOT NULL,
  "created_at" timestamptz NULL,
  "updated_at" timestamptz NULL,
  "deleted_at" timestamptz NULL,
  "username" character varying(150) NULL,
  "full_name" character varying(200) NULL,
  "email" text NULL,
  "country" character varying(100) NULL,
  "city" character varying(100) NULL,
  "phone" character varying(11) NULL,
  "birthday" timestamptz NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "uni_customers_username" UNIQUE ("username")
);
-- Create index "idx_customers_deleted_at" to table: "customers"
CREATE INDEX "idx_customers_deleted_at" ON "customers" ("deleted_at");
-- Create index "idx_customers_full_name" to table: "customers"
CREATE INDEX "idx_customers_full_name" ON "customers" ("full_name");
