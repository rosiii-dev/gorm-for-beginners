-- Create "addresses" table
CREATE TABLE "addresses" (
  "id" bigserial NOT NULL,
  "created_at" timestamptz NULL,
  "updated_at" timestamptz NULL,
  "deleted_at" timestamptz NULL,
  "country" character varying(100) NULL,
  "city" character varying(100) NULL,
  "phone" character varying(11) NULL,
  PRIMARY KEY ("id")
);
-- Create index "idx_addresses_deleted_at" to table: "addresses"
CREATE INDEX "idx_addresses_deleted_at" ON "addresses" ("deleted_at");
-- Modify "customers" table
ALTER TABLE "customers" DROP COLUMN "country", DROP COLUMN "city", DROP COLUMN "phone", ADD COLUMN "address_id" bigint NULL, ADD CONSTRAINT "fk_customers_address" FOREIGN KEY ("address_id") REFERENCES "addresses" ("id") ON UPDATE CASCADE ON DELETE SET NULL;
