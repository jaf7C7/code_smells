const VOLUMETRIC_DIVISOR = 5000;
const FRAGILE_SURCHARGE = 3;
const DOMESTIC_BASE_PRICE = 4.5;
const DOMESTIC_PRICE_PER_KG = 1.2;
const INTERNATIONAL_BASE_PRICE = 12;
const INTERNATIONAL_PRICE_PER_KG = 3.8;

function domesticQuote(parcel) {
  const volumetricWeight = (parcel.lengthCm * parcel.widthCm * parcel.heightCm) / VOLUMETRIC_DIVISOR;
  const chargeableWeight = Math.max(parcel.weightKg, volumetricWeight);
  let price = DOMESTIC_BASE_PRICE + chargeableWeight * DOMESTIC_PRICE_PER_KG;
  if (parcel.fragile) {
    price += FRAGILE_SURCHARGE;
  }
  return Math.round(price * 100) / 100;
}

function internationalQuote(parcel) {
  const volumetricWeight = (parcel.lengthCm * parcel.widthCm * parcel.heightCm) / VOLUMETRIC_DIVISOR;
  const chargeableWeight = Math.max(parcel.weightKg, volumetricWeight);
  let price = INTERNATIONAL_BASE_PRICE + chargeableWeight * INTERNATIONAL_PRICE_PER_KG;
  if (parcel.fragile) {
    price += FRAGILE_SURCHARGE;
  }
  return Math.round(price * 100) / 100;
}

module.exports = { domesticQuote, internationalQuote };
