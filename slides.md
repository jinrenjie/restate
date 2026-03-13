---
mdc: true
css: unocss
title: Build Innately Resilient Backends and AI Agents
clicks: 1
layout: center
preload: false
glowSeed: 229
drawings:
  persist: true
routerMode: hash
transition: fade-out
aspectRatio: 16/9
colorSchema: dark
highlighter: shiki
lineNumbers: false
exportFilename: build-innately-resilient-backends-and-ai-agents.pdf
---

<div translate-x--14>
  <h1>Build Innately Resilient Backends and AI Agents</h1>
  <div text-left v-after transition duration-500 ease-in-out
      :class="$clicks < 1 ? 'translate-y-20 opacity-0' : 'translate-y-0 opacity-100'">
    <span text="[#C9C8CF]">
      Built on Restate Single-node or Cluster
    </span>
  </div>
</div>

---
class: px-35
layout: intro
glowSeed: 205
---

<div justify-center>
  <div flex flex-col items-center text-center transition duration-500 ease-in-out class="fade-in-up">
    <img src="/avatar.jpg" w-50 h-50 rounded-full object-cover mb-5>
    <span font-semibold text-3xl>George King</span>
    <div items-center>
      <div>
        <span class="opacity-70">I am because you are.</span>
      </div>
      <div text-sm flex items-center justify-center gap-2 mt-4>
        <div>
          <a rounded-full m-1 h-8 w-8 object-cover style="display: inline-flex; line-height:15px" text-12 href="https://x.com/GeorgeBornAgain" target="_blank" i-ri:twitter-fill></a>
          <a rounded-full m-1 h-8 w-8 object-cover style="display: inline-flex; line-height:15px" text-12 href="https://github.com/jinrenjie" target="_blank" i-ri:github-fill></a>
          <a rounded-full m-1 h-8 w-8 object-cover style="display: inline-flex; line-height:15px" text-12 href="https://george.betterde.com" target="_blank" i-carbon:linux></a>
        </div>
      </div>
    </div>
  </div>
</div>

---
class: px-24
layout: intro
glowSeed: 205
---

<div justify-center text-center>
  <div class="fade-in-down">
    <div flex justify-center items-center gap-6 m-10>
      <img src="/restate-logo.png" h-40 />
    </div>
  </div>
  <div class="fade-in-up">
    <div items-center gap-6>
      <span text-4xl text="[#FFFFFF]"><a href="https://restate.dev" target="_blank">Restate</a></span>
      <div m-4>Focus on your logic, Not failure mechanics!</div>
    </div>
  </div>
</div>

---
class: py-10
glowSeed: 100
---

# WHY: Do We Need Restate

<div mt-10 />

<div grid grid-cols-3 gap-3 h-75>

<v-clicks>

<div border="2 solid white/5" rounded-lg overflow-hidden bg="white/5" backdrop-blur-sm h-full>
  <div flex items-center bg="white/10" backdrop-blur px-3 py-2 rounded-md>
    <div i-carbon:warning-alt text-amber-300 text-sm mr-2 />
    <div font-semibold>
      AI Challenges
    </div>
  </div>
  <div px-4 py-3>
    <div flex flex-col gap-3>
      <div>
        <div text-sm font-medium>Latency-heavy</div>
        <div text-xs opacity-70>AI response latency increased from ~20 seconds to 50-80 seconds.</div>
      </div>
      <div>
        <div text-sm font-medium>Cost-sensitive</div>
        <div text-xs opacity-70>Server costs and API call costs for indiscriminate retry.</div>
      </div>
      <div>
        <div text-sm font-medium>Non-deterministic</div>
        <div text-xs opacity-70>Issues such as LLM hallucinations and caching can lead to unpredictable or unexpected responses.</div>
      </div>
    </div>
  </div>
</div>

<div border="2 solid white/5" rounded-lg overflow-hidden bg="white/5" backdrop-blur-sm h-full>
  <div flex items-center bg="white/10" backdrop-blur px-3 py-2 rounded-md>
    <div i-carbon:idea text-amber-300 text-sm mr-2 />
    <div font-semibold>
      System Challenges
    </div>
  </div>
  <div px-4 py-3>
    <div flex flex-col gap-3>
      <div>
        <div text-sm font-medium>Weak Concurrency Model</div>
        <div text-xs opacity-70>Limited support for asynchronous I/O. Achieving high concurrency requires significant effort with limited returns.</div>
      </div>
      <div>
        <div text-sm font-medium>Limited Task Control</div>
        <div text-xs opacity-70>Running tasks cannot be easily paused, terminated, or retried.</div>
      </div>
      <div>
        <div text-sm font-medium>Complex Monolithic Services</div>
        <div text-xs opacity-70>Defensive code such as retries, transactions, and compensation logic is scattered across the codebase, increasing developer cognitive load.</div>
      </div>
    </div>
  </div>
</div>

<div border="2 solid white/5" rounded-lg overflow-hidden bg="white/5" backdrop-blur-sm h-full>
  <div flex items-center bg="white/10" backdrop-blur px-3 py-2 rounded-md>
    <div i-carbon:data-check text-green-300 text-sm mr-2 />
    <div font-semibold>
      Service Observability
    </div>
  </div>
  <div px-4 py-3>
    <div flex flex-col gap-3>
      <div>
        <div text-sm font-medium>Fragmented Logs</div>
        <div text-xs opacity-70>Logs are scattered across different systems, making aggregation difficult and automated cleanup nearly impossible.</div>
      </div>
      <div>
        <div text-sm font-medium>Service Metrics</div>
        <div text-xs opacity-70>Lack of comprehensive service metrics makes it difficult to evaluate system load and performance.</div>
      </div>
      <div>
        <div text-sm font-medium>Service Call Tracing</div>
        <div text-xs opacity-70>Service execution is largely invisible to developers and operators, making troubleshooting time-consuming.</div>
      </div>
    </div>
  </div>
</div>

</v-clicks>

</div>

<div v-click mt-10 flex justify-center>
  <div
    border="2 solid white/5" bg="white/5" backdrop-blur-sm
    rounded-lg px-6 py-3 flex items-center gap-3
  >
    <div i-carbon:idea text-yellow-300 text-2xl />
    <span text-lg>The growing demand for AI-powered services introduces challenges beyond traditional systems.</span>
  </div>
</div>

---
class: py-10
glowSeed: 123
---

# WHAT: Is a State Machine

<span>In the computer world, Everything is a State Machine.</span>

<div mt-4 />

<div flex items-center gap-4>

<v-clicks>
  <div
    :class="$clicks < 1 ? 'translate-x--20 opacity-0' : 'translate-x-0 opacity-100'"
    rounded-lg
    border="2 solid yellow-800" bg="yellow-800/20"
    backdrop-blur
    flex-1 h-full
    transition duration-500 ease-in-out
  >
    <div px-2 py-12 flex items-center justify-center>
      <div i-carbon:data-reference text-yellow-300 h-20 w-20 />
    </div>
    <div bg="yellow-800/30" w-full px-4 py-2 h="5rem" flex items-center justify-center text-center>
      <span>Data</span>
    </div>
  </div>
  <div
    :class="$clicks < 2 ? 'translate-x--20 opacity-0' : 'translate-x-0 opacity-100'"
    rounded-lg
    border="2 solid sky-800" bg="sky-800/20"
    backdrop-blur
    flex-1 h-full
    transition duration-500 ease-in-out
  >
    <div px-2 py-12 flex items-center justify-center>
      <div i-carbon:chat-operational text-sky-300 h-20 w-20 />
    </div>
    <div bg="sky-800/30" w-full px-4 py-2 h="5rem" flex items-center justify-center text-center>
      <span>Action</span>
    </div>
  </div>
  <div
    :class="$clicks < 3 ? 'translate-x--20 opacity-0' : 'translate-x-0 opacity-100'"
    rounded-lg
    border="2 solid lime-800" bg="lime-800/20"
    backdrop-blur
    flex-1 h-full
    transition duration-500 ease-in-out
  >
    <div px-2 py-12 flex items-center justify-center>
      <div i-carbon:calls-all text-lime-300 h-20 w-20 />
    </div>
    <div bg="lime-800/30" w-full px-4 py-2 h="5rem" flex items-center justify-center text-center>
      <span>Event</span>
    </div>
  </div>
  <div
    :class="$clicks < 4 ? 'translate-x--20 opacity-0' : 'translate-x-0 opacity-100'"
    rounded-lg
    border="2 solid emerald-800" bg="emerald-800/20"
    backdrop-blur
    flex-1 h-full
    transition duration-500 ease-in-out
  >
    <div px-2 py-12 flex items-center justify-center>
      <div i-carbon:carbon-for-ibm-product text-emerald-300 h-20 w-20 />
    </div>
    <div bg="emerald-800/30" w-full px-4 py-2 h="5rem" flex items-center justify-center text-center>
      <span>Transition</span>
    </div>
  </div>
</v-clicks>

</div>

<div v-click flex flex-col mt-4 bg="red-800/20" border="2 solid red-800/50" rounded-lg>
  <div bg="red-800/30" px-4 py-2 text-red-200 flex items-center>
    <div i-carbon:data-enrichment-add mr-2 /> Core Competencies
  </div>
  <div flex justify-between px-6 py-4 text-sm>
    <div flex items-center gap-2>
      <div i-carbon:ibm-cloud-backup-and-recovery text-red-300 text-xl />
      <span>Recoverable</span>
    </div>
    <div flex items-center gap-2>
      <div i-carbon:repeat text-red-300 text-xl />
      <span>Replayable</span>
    </div>
    <div flex items-center gap-2>
      <div i-carbon:center-circle text-red-300 text-xl />
      <span>Observable</span>
    </div>
  </div>
</div>

<div v-click text-center mt-4>
  <a target="_blank" href="https://oimo.io/works/life/">Game of Life -- Cellular automata</a>
</div>

---
class: py-10
glowSeed: 175
---

# Traffic Governance Model

<div mt-30>
  <img v-click src="/restate-request-flow.png">
</div>

---
class: px-10
layout: center
glowSeed: 205
---

<img width="1800px" src="/restate-core.png">

---
class: py-10
glowSeed: 215
---

# WHAT: Does Restate Provide

<span>Flexible multi-source data integration</span>

<div mt-10 />

<div flex flex-col items-center>
  <div
    grid grid-cols-3 gap-6
    w-full max-w-200
  >
    <!-- Card 1: ML Model Repositories -->
    <div
      v-click="1"
      border="2 solid sky-800" bg="sky-800/20"
      rounded-lg overflow-hidden
      transition duration-500 ease-in-out
      :class="$clicks < 1? 'opacity-0 translate-y-20' : 'opacity-100 translate-y-0'"
    >
      <div bg="sky-800/40" px-4 py-2 flex items-center justify-center text-sm>
        <span font-bold>Service</span>
      </div>
      <div px-4 py-4 flex flex-col gap-3>
        <div flex items-center gap-3>
          <div>
            <div font-semibold>Certainty</div>
            <div text-xs text-zinc-400>Use Durable Execution to run requests to completion</div>
          </div>
        </div>
        <div flex items-center gap-3>
          <div>
            <div font-semibold>Serverless</div>
            <div text-xs text-zinc-400>Scale horizontally with high concurrency</div>
          </div>
        </div>
        <div flex items-center gap-3>
          <div>
            <div font-semibold>Stateless</div>
            <div text-xs text-zinc-400>No shared state between requests</div>
          </div>
        </div>
      </div>
    </div>
    <!-- Card 2: Environment & Package Sources -->
    <div
      v-click="2"
      border="2 solid purple-800" bg="purple-800/20"
      rounded-lg overflow-hidden
      transition duration-500 ease-in-out
      :class="$clicks < 2 ? 'opacity-0 translate-y-20' : 'opacity-100 translate-y-0'"
    >
      <div bg="purple-800/40" px-4 py-2 flex items-center justify-center text-sm>
        <span font-bold>Virtual Object</span>
      </div>
      <div px-4 py-4 flex flex-col gap-3>
        <div flex items-center gap-3>
          <div>
            <div font-semibold text-base>Key/Value Storage</div>
            <div text-xs text-zinc-400>K/V state retained indefinitely and shared across requests</div>
          </div>
        </div>
        <div flex items-center gap-3>
          <div>
            <div font-semibold text-base>Concurrency</div>
            <div text-xs text-zinc-400>Concurrent execution of shared handlers (read-only)</div>
          </div>
        </div>
        <div flex items-center gap-3>
          <div>
            <div font-semibold text-base>Scaling</div>
            <div text-xs text-zinc-400>Horizontal scaling with state consistency</div>
          </div>
        </div>
      </div>
    </div>
    <!-- Card 3: Storage & Version Control -->
    <div
      v-click="3"
      border="2 solid indigo-800" bg="indigo-800/20"
      rounded-lg overflow-hidden
      transition duration-500 ease-in-out
      :class="$clicks < 3 ? 'opacity-0 translate-y-20' : 'opacity-100 translate-y-0'"
    >
      <div bg="indigo-800/40" px-4 py-2 flex items-center justify-center text-sm>
        <span font-bold>Workflow</span>
      </div>
      <div px-4 py-4 flex flex-col gap-3>
        <div flex items-center gap-3>
          <div>
            <div font-semibold text-base>Sequential</div>
            <div text-xs text-zinc-400>Use Durable Execution to run requests to completion</div>
          </div>
        </div>
        <div flex items-center gap-3>
          <div>
            <div font-semibold text-base>Signal</div>
            <div text-xs text-zinc-400>Concurrent signal processing, status query waiting events, etc</div>
          </div>
        </div>
        <div flex items-center gap-3>
          <div>
            <div font-semibold text-base>Complex business</div>
            <div text-xs text-zinc-400>Optimized APIs for workflow interaction and lifecycle management</div>
          </div>
        </div>
      </div>
    </div>
  </div>

  <div
    v-click="4"
    mt-8 flex justify-center
    transition duration-500 ease-in-out
    :class="$clicks < 4 ? 'opacity-0 scale-90' : 'opacity-100 scale-100'"
  >
    <div
      bg="sky-900/30"
      rounded-lg py-3 px-6 text-center flex items-center gap-3
    >
      <div i-carbon:connection text-green-300 text-2xl />
      <div>
        <div text-xl font-bold>And that’s just the beginning</div>
        <div text-sm mt-1>There’s a whole world of possibilities waiting for you to explore.</div>
      </div>
    </div>
  </div>
</div>

---
glowSeed: 12129
---

# Deploy Services Anywhere

<div class="mt-6 flex justify-center">
  <div class="relative w-120 h-60">
    <div v-click class="absolute inset-0 flex items-center justify-center">
      <div class="text-[150px] i-logos:kubernetes" />
    </div>
    <div v-click class="absolute top-28 left--14">
      <div class="text-4xl i-logos:vercel" />
    </div>
    <div v-click class="absolute top-28 right--28">
      <h2>AWS Lambda</h2>
    </div>
    <div v-click class="absolute bottom--28 left-48">
      <div class="text-[100px] i-devicon:docker" />
    </div>
    <div v-click class="absolute bottom--1 left--12">
      <div class="text-[#FFF] text-4xl i-logos:cloudflare" />
    </div>
    <div v-click class="absolute bottom--4 right-8">
      <div class="text-4xl i-logos:deno" />
    </div>
  </div>
</div>

<div v-click class="mt-38 text-center">
  <p class="opacity-70">Restate allows you to deploy any of your services anywhere.</p>
</div>

---
glowSeed: 12129
---

# Support Programming Language

<div class="mt-6 flex justify-center">
  <div class="relative w-120 h-60">
    <div v-click class="absolute inset-0 flex items-center justify-center">
      <div class="text-[150px] i-logos:python" />
    </div>
    <div v-click class="absolute top-37 left--14">
      <div class="text-4xl i-logos:typescript" />
    </div>
    <div v-click class="absolute top-8 right--1">
      <div class="text-14xl i-logos:go" />
    </div>
    <div v-click class="absolute bottom--28 left-48">
      <div class="text-[100px] i-logos:rust" />
    </div>
    <div v-click class="absolute top-8">
      <div class="text-[#FFF] text-4xl i-logos:java" />
    </div>
    <div v-click class="absolute top-37 right--14">
      <div class="text-4xl i-logos:kotlin" />
    </div>
  </div>
</div>

---
layout: center
class: text-center
---

# Get Started with Restate

<div class="mt-8 text-xl opacity-80">
  Restate server
</div>

<div class="mt-4 /5 backdrop-blur-sm border border-white/10 rounded-lg px-1 py-1 text-left">

::code-group

```sh [Homebrew]
$ brew install restatedev/tap/restate-server restatedev/tap/restate
$ restate-server
```

```sh [Docker]
$ docker run --name restate_dev --rm \
  -p 8080:8080 -p 9070:9070 -p 9071:9071 \
  --add-host=host.docker.internal:host-gateway \
  docker.restate.dev/restatedev/restate:latest
```

::

</div>

<div class="mt-8 text-xl opacity-80">
  Restate CLI
</div>

<div class="mt-4 /5 backdrop-blur-sm border border-white/10 rounded-lg px-1 py-1 text-left">

::code-group

```sh [Homebrew]
$ brew install restatedev/tap/restatectl
$ restatectl --help
```

```sh [Docker]
$ docker run -it --network=host --entrypoint restatectl \
  docker.restate.dev/restatedev/restate:latest \
  nodes ls
```

::
</div>

---
class: py-10
glowSeed: 250
---

# Use Cases

<span>Restate supports the following main use cases.</span>

<div mt-12 />

<div
  grid grid-cols-3 gap-4
  transition duration-500 ease-in-out h-90
  :class="$clicks < 1 ? 'opacity-0 scale-90' : 'opacity-100 scale-100'"
>
  <v-clicks>
  <div
    border="2 solid lime-800" bg="lime-800/20"
    rounded-lg p-5 flex flex-col items-center
    transition-all duration-500 h-full
  >
    <div mb-4 flex-1 flex items-center justify-center>
      <div i-carbon:ibm-engineering-workflow-mgmt text-yellow-500 text="[100px]" />
    </div>
    <div font-bold text-xl>Workflow</div>
    <div text-center text-sm opacity-70 mt-1>Build complex workflow-driven systems with ease</div>
    <div text-xs mt-3 bg="lime-900/30" rounded-lg px-3 py-1>
      From Hours To Minutes
    </div>
  </div>

  <div
    border="2 solid cyan-800" bg="cyan-800/20"
    rounded-lg p-5 flex flex-col items-center
    transition-all duration-500 h-full
  >
    <div mb-4 flex-1 flex items-center justify-center>
      <div i-carbon:microservices-1 text-indigo-500 text="[100px]" />
    </div>
    <div font-bold text-xl>Microservice</div>
    <div text-sm text-center opacity-70 mt-1>Helps you orchestrate your distributed services</div>
    <div text-xs mt-3 bg="cyan-900/30" rounded-lg px-3 py-1>
      Wherever They Run
    </div>
  </div>

  <div
    border="2 solid purple-800" bg="purple-800/20"
    rounded-lg p-5 flex flex-col items-center
    transition-all duration-500 h-full
  >
    <div mb-4 flex-1 flex items-center justify-center>
      <div i-carbon:queued text-violet-500 text="[100px]" />
    </div>
    <div font-bold text-xl>Queue</div>
    <div text-sm text-center opacity-70 mt-1>You can treat it as an advanced event-driven queue service</div>
    <div text-xs mt-3 bg="purple-900/30" rounded-lg px-3 py-1>
      Scale As You Need
    </div>
  </div>
  </v-clicks>
</div>

---
class: py-10
---

# Flexible and Configurable Retry Policies

```yaml {5|7-18|39-49}{maxHeight:'85%'}
import * as restate from '@restatedev/restate-sdk'
import z from 'zod'

export const echoService = restate.service({
    name: 'EchoService',
    options: {
        retryPolicy: {
            initialInterval: { seconds: 5 },
            maxInterval: { seconds: 30 },
            maxAttempts: 5,
            onMaxAttempts: "pause",
            exponentiationFactor: 2,
        },
        abortTimeout: { minutes: 15 },
        inactivityTimeout: { minutes: 15 },
        idempotencyRetention: { minutes: 1 },
        journalRetention: { minutes: 1 },
        ingressPrivate: false,
    },
    handlers: {
        greet: restate.handlers.handler({
            input: restate.serde.schema(z.object({
                greeting: z.string()
            })),
            output: restate.serde.schema(z.object({
                id: z.string(),
                greeting: z.string(),
                response: z.string()
            })),
        }, async (ctx: restate.Context, { greeting }) => {
            const uuid = ctx.rand.uuidv4()
            return {
                id: uuid,
                greeting: greeting,
                response: "Hi there!",
            }
        }),
        random: restate.handlers.handler({
            retryPolicy: {
                initialInterval: { seconds: 1 },
                maxInterval: { seconds: 30 },
                maxAttempts: 10,
                onMaxAttempts: "pause",
            },
            abortTimeout: { minutes: 15 },
            inactivityTimeout: { minutes: 15 },
            idempotencyRetention: { days: 3 },
            journalRetention: { days: 7 },
            ingressPrivate: true,
        }, async (ctx: restate.Context) => {
            const number = Math.random();
            if (number < 0.8) {
                ctx.console.info(`The random number is ${number}`)
                throw new Error('Service Error')
            }
            return {
                number: ctx.rand.random()
            }
        })
    }
});
```

---
class: py-10
---

# OpenAPI Support

```go {9-14|18|24-25}{maxHeight:'80%'}
package product

import (
	"fmt"

	restate "github.com/restatedev/sdk-go"
)

type Product struct {
	ID     string   `json:"id,omitempty"`
	Name   string   `json:"name"`
	Desc   string   `json:"desc"`
	Images []string `json:"images"`
}

type Service struct{}

func (Service) Create(ctx restate.Context, payload Product) (Product, error) {
	return payload, nil
}

func BuildService() restate.ServiceDefinition {
	service := Service{}
	return restate.NewService("product").
		Handler("create", restate.NewServiceHandler(service.Create))
}
```

<div v-click class="absolute right-8 top-16">
  <div class="/5 backdrop-blur-sm border border-white/10 rounded-lg px-2 py-2">
    <img style="height: 420px" src="/open-api.png">
  </div>
</div>

---
class: py-10
---

# Recipes & Examples

Learn how to do common tasks with Restate.

<ul>
  <li v-click m-8 text-6>Service Retry (Go)</li>
  <li v-click m-8 text-6>Task Scheduling (Go)</li>
  <li v-click m-8 text-6>Async Call External APIs (TS)</li>
  <li v-click m-8 text-6>AI Agent with Vercel AI SDK (TS)</li>
  <li v-click m-8 text-6>Subscribe to topics from a Redpanda</li>
</ul>

---
class: px-24
layout: intro
glowSeed: 205
---

<div justify-center text-center>
  <div class="fade-in-down">
    <div flex justify-center items-center gap-6 m-10>
      <h1>Thank You!</h1>
    </div>
  </div>
  <div class="fade-in-up">
    <div items-center gap-6>
      <p>I hope this is helpful.</p>
      <br>
      <p>Happy hacking…</p>
    </div>
  </div>
</div>
