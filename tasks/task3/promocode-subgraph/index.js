import { ApolloServer } from '@apollo/server';
import { startStandaloneServer } from '@apollo/server/standalone';
import { buildSubgraphSchema } from '@apollo/subgraph';
import gql from 'graphql-tag';
import fetch from 'node-fetch';

const MONOLITH_URL = process.env.MONOLITH_URL || 'http://localhost:8080';
const PROMOS_API = `${MONOLITH_URL.replace(/\/$/, '')}/api/promos`;

async function fetchPromoByCode(code) {
  const res = await fetch(`${PROMOS_API}/${encodeURIComponent(code)}`, {
    headers: { Accept: 'application/json' },
  });
  if (!res.ok) {
    if (res.status === 404) return null;
    throw new Error(`Promo API error: ${res.status} ${res.statusText}`);
  }
  return res.json();
}

async function validatePromoFromMonolith(code, isVipUser = false) {
  const promo = await fetchPromoByCode(code);
  if (!promo) return null;
  if (promo.expired) return null;
  if (promo.vipOnly && !isVipUser) return null;
  return promo;
}

function promoToDiscountInfo(promo, originalDiscount = 0, hotelId = null) {
  if (!promo) {
    return {
      isValid: false,
      originalDiscount,
      finalDiscount: originalDiscount,
      description: null,
      expiresAt: null,
      applicableHotels: [],
    };
  }
  const finalDiscount = Math.max(originalDiscount, promo.discount ?? 0);
  return {
    isValid: true,
    originalDiscount,
    finalDiscount,
    description: promo.description ?? null,
    expiresAt: promo.validUntil ?? null,
    applicableHotels: [], // монолит не хранит по отелям; при миграции в отдельный сервис можно заполнять
  };
}

const typeDefs = gql`
  extend schema
    @link(url: "https://specs.apollo.dev/federation/v2.0", import: ["@key", "@external", "@requires", "@override"])

  extend type Booking @key(fields: "id") {
    id: ID! @external
    promoCode: String @external
    discountPercent: Float! @override(from: "booking") @requires(fields: "promoCode")
    discountInfo: DiscountInfo @requires(fields: "promoCode")
  }

  type DiscountInfo {
    isValid: Boolean!
    originalDiscount: Float!
    finalDiscount: Float!
    description: String
    expiresAt: String
    applicableHotels: [ID!]!
  }

  type Query {
    validatePromoCode(code: String!, hotelId: ID): DiscountInfo!
    activePromoCodes: [DiscountInfo!]!
  }
`;

const resolvers = {
  Booking: {
    __resolveReference(booking) {
      return booking;
    },
    async discountPercent(booking) {
      const original = Number(booking.discountPercent) || 0;
      if (!booking.promoCode) return original;
      const promo = await validatePromoFromMonolith(booking.promoCode, false);
      if (!promo) return original;
      return Math.max(original, promo.discount ?? 0);
    },
    async discountInfo(booking) {
      const original = Number(booking.discountPercent) || 0;
      if (!booking.promoCode) {
        return promoToDiscountInfo(null, original, booking.hotelId);
      }
      const promo = await validatePromoFromMonolith(booking.promoCode, false);
      return promoToDiscountInfo(promo, original, booking.hotelId);
    },
  },
  Query: {
    async validatePromoCode(_, { code, hotelId }) {
      const promo = await validatePromoFromMonolith(code, false);
      return promoToDiscountInfo(promo, 0, hotelId);
    },
    async activePromoCodes() {
      // В монолите нет GET /api/promos (список); при миграции в отдельный сервис — реализовать
      return [];
    },
  },
};

const server = new ApolloServer({
  schema: buildSubgraphSchema([{ typeDefs, resolvers }]),
});

const port = Number(process.env.PORT) || 4003;
startStandaloneServer(server, {
  listen: { port },
  context: async ({ req }) => ({ req }),
}).then(() => {
  console.log(`✅ Promocode subgraph ready at http://localhost:${port}/`);
  console.log('   Monolith promos API:', PROMOS_API);
});
