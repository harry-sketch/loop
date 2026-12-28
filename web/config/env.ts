import "server-only";

import z from "zod";

const envSchema = z.object({
  API_URL: z.url({ protocol: /^https?$/ }),
});

const parsedData = envSchema.safeParse(process.env);

if (!parsedData.success) {
  const errors = parsedData.error.issues
    .map(({ path, message }) => `${path.join(".")}: ${message}`)
    .join("\n");

  throw new Error(`Invalid Env:\n${errors}`);
}

export const env = parsedData.data;
