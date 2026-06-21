import { z } from 'zod';

const SPECIAL = `!@#$%^&*()_+-=[]{};':"|\\,.<>/?`;

export const passwordSchema = z
  .string()
  .min(4, 'At least 4 characters')
  .max(72, 'At most 72 bytes')
  .refine((s) => Array.from(s).some((c) => SPECIAL.includes(c)), {
    message: 'Must include at least 1 special character',
  });

export const nameSchema = z
  .string()
  .min(1, 'Name is required')
  .max(60, 'Name must be 1–60 characters')
  .transform((s) => s.trim());

export const emailSchema = z
  .string()
  .min(1, 'Email is required')
  .max(254, 'Email is too long')
  .email('Enter a valid email address')
  .transform((s) => s.trim().toLowerCase());

export const loginSchema = z.object({
  email: emailSchema,
  password: z.string().min(1, 'Password is required'),
});

export const signupSchema = z
  .object({
    name: nameSchema,
    email: emailSchema,
    password: passwordSchema,
    password_confirm: z.string(),
  })
  .refine((d) => d.password === d.password_confirm, {
    path: ['password_confirm'],
    message: 'Passwords do not match',
  });

export const featureSchema = z.object({
  title: z.string().min(2, 'At least 2 characters').max(100, 'At most 100 characters').transform((s) => s.trim()),
  description: z
    .string()
    .min(2, 'At least 2 characters')
    .max(200, 'At most 200 characters')
    .transform((s) => s.trim()),
});

export type LoginValues = z.infer<typeof loginSchema>;
export type SignupValues = z.infer<typeof signupSchema>;
export type FeatureValues = z.infer<typeof featureSchema>;
