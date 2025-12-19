ARG DENO_VERSION
FROM denoland/deno:${DENO_VERSION} AS deps

WORKDIR /app

COPY deno.jsonc .
COPY deno.lock .
RUN deno install --frozen

FROM denoland/deno:${DENO_VERSION} AS build

WORKDIR /app

COPY --from=deps /app .
COPY tsconfig.* .
COPY vite.config.ts .
COPY ./frontend/ ./frontend/

RUN deno task build

FROM denoland/deno:${DENO_VERSION} AS prod

ARG VITE_API_URL

WORKDIR /app

COPY --from=build /app .

ENV VITE_API_URL=${VITE_API_URL}
EXPOSE 5173
EXPOSE 4173
CMD ["deno", "task", "preview"]
