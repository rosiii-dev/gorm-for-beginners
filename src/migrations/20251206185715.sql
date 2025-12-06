-- Modify "user_languages" table
ALTER TABLE "user_languages" DROP CONSTRAINT "user_languages_pkey", ADD PRIMARY KEY ("language_id", "customer_id");
