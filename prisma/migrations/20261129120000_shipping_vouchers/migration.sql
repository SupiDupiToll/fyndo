-- Versandgutscheine für den Concierge-Service
CREATE TYPE "ShippingVoucherBenefit" AS ENUM ('FREE_SHIPPING', 'SHIPPING_DISCOUNT');
CREATE TYPE "ShippingVoucherActivationStatus" AS ENUM ('ACTIVE', 'USED', 'CANCELLED');

CREATE TABLE "ShippingVoucher" (
    "id" TEXT NOT NULL,
    "title" TEXT NOT NULL,
    "description" TEXT,
    "merchantId" INTEGER,
    "shopName" TEXT NOT NULL,
    "shopDomain" TEXT,
    "logoUrl" TEXT,
    "benefit" "ShippingVoucherBenefit" NOT NULL DEFAULT 'FREE_SHIPPING',
    "discountCents" INTEGER,
    "maxUses" INTEGER,
    "perUserLimit" INTEGER NOT NULL DEFAULT 1,
    "validUntil" TIMESTAMP(3),
    "isActive" BOOLEAN NOT NULL DEFAULT true,
    "createdAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updatedAt" TIMESTAMP(3) NOT NULL,

    CONSTRAINT "ShippingVoucher_pkey" PRIMARY KEY ("id")
);

CREATE TABLE "ShippingVoucherActivation" (
    "id" TEXT NOT NULL,
    "voucherId" TEXT NOT NULL,
    "userId" TEXT NOT NULL,
    "code" TEXT NOT NULL,
    "status" "ShippingVoucherActivationStatus" NOT NULL DEFAULT 'ACTIVE',
    "activatedAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "usedAt" TIMESTAMP(3),
    "createdAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "ShippingVoucherActivation_pkey" PRIMARY KEY ("id")
);

CREATE UNIQUE INDEX "ShippingVoucherActivation_code_key" ON "ShippingVoucherActivation"("code");
CREATE INDEX "ShippingVoucher_isActive_validUntil_idx" ON "ShippingVoucher"("isActive", "validUntil");
CREATE INDEX "ShippingVoucherActivation_voucherId_status_idx" ON "ShippingVoucherActivation"("voucherId", "status");
CREATE INDEX "ShippingVoucherActivation_userId_idx" ON "ShippingVoucherActivation"("userId");

ALTER TABLE "ShippingVoucherActivation" ADD CONSTRAINT "ShippingVoucherActivation_voucherId_fkey" FOREIGN KEY ("voucherId") REFERENCES "ShippingVoucher"("id") ON DELETE CASCADE ON UPDATE CASCADE;
ALTER TABLE "ShippingVoucherActivation" ADD CONSTRAINT "ShippingVoucherActivation_userId_fkey" FOREIGN KEY ("userId") REFERENCES "User"("id") ON DELETE CASCADE ON UPDATE CASCADE;
