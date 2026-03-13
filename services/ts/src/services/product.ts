import {z} from "zod";
import {Output, generateText} from "ai";
import {createOpenAI} from "@ai-sdk/openai";
import * as restate from "@restatedev/restate-sdk";

const customOpenAI = createOpenAI({
    apiKey: Bun.env.OPENAI_API_KEY ?? process.env.OPENAI_API_KEY,
    baseURL: Bun.env.OPENAI_BASE_URL ?? "https://api.openai.com/v1",
});

export const productInformationWorkflow = restate.workflow({
    name: "ImproveProductInformation",
    options: {
        retryPolicy: {
            initialInterval: {
                seconds: 1
            },
            maxInterval: {
                seconds: 30
            },
            maxAttempts: 10,
            onMaxAttempts: "pause",
        },
        abortTimeout: {
            minutes: 15
        },
        inactivityTimeout: {
            minutes: 15
        },
        idempotencyRetention: {
            minutes: 5
        },
        workflowRetention: {
            minutes: 5
        },
        journalRetention: {
            minutes: 5
        },
        ingressPrivate: false,
        enableLazyState: true,
    },
    handlers: {
        run: async (ctx: restate.Context, payload: {
            model: string,
            system: string,
            prompt: string
        }) => {
            const aiResponse = await ctx.run('sendRequestViaVercelSDK', async () => {
                ctx.console.log('Calling sendRequestViaVercelSDK!');
                const result = await generateText({
                    model: customOpenAI(payload.model),
                    system: payload.system,
                    prompt: payload.prompt,
                    output: Output.object({
                        schema: z.object({
                            lang: z.enum([
                                "en",
                                "cs",
                                "sv",
                                "fr",
                                "de",
                                "no",
                                "da",
                                "nl",
                                "es",
                                "fi",
                                "gr",
                                "hu",
                                "it",
                                "pl",
                                "pt",
                                "ro",
                                "sk",
                                "el",
                            ]),
                            title: z.string(),
                            advantages: z.array(
                                z.object({
                                    summary: z.string(),
                                    description: z.string(),
                                }),
                            ),
                            packaging: z.array(z.string()),
                            bullet_points: z.array(z.string()),
                            specifications: z.array(z.string()),
                        }),
                    }),
                });
                return {
                    // text: result.text,
                    usage: result.usage,
                    output: result.output,
                };
            });

            const callbackResponse = await ctx.run('CallbackToINF', async () => {
                // if (Math.random() < 0.8) {
                //     ctx.console.error('This service has a 30% chance of failure.');
                //     throw new Error('Internal Error');
                // }

                const request = new Request('http://localhost:3000/api/callback', {
                    body: JSON.stringify(aiResponse.output),
                    method: "POST",
                    headers: {
                        "Content-Type": "application/json",
                    },
                });

                const response = await fetch(request);

                ctx.console.log(response);

                if (!response.ok) {
                    throw new Error(`Callback failed with status ${response.status}: ${response.statusText}`);
                }

                return await response.json();
            })

            return {
                ai: aiResponse,
                callback: callbackResponse,
            };
        },
    }
});