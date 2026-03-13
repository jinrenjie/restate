import * as restate from '@restatedev/restate-sdk'
import z from 'zod'

const Platform = z.object({
    id: z.string(),
    name: z.string(),
    slub: z.string(),
    icon: z.string(),
    urls: z.object({
        scp: z.string(),
        docs: z.string(),
        store: z.string(),
    }),
    operator: z.string(),
})

const Environment = z.object({
    auth: z.object({
        method: z.string(),
    }),
    baseUrl: z.string(),
});

const Market = z.object({
    id: z.string(),
    name: z.string(),
    alias: z.string(),
    country: z.string(),
    currency: z.string(),
    language: z.string(),
    commission: z.int(),
    additional: z.object(),
    environment: z.enum(['test', 'live']),
    environments: z.object({
        test: Environment,
        live: Environment
    })
});

const platform = restate.object({
    name: 'Platform',
    options: {},
    handlers: {
        create: restate.createObjectHandler({
            input: restate.serde.schema(Platform)
        }, async (ctx: restate.Context, payload) => {

        })
    }
})