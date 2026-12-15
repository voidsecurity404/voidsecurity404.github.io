import { defineCollection } from 'astro:content';
import { glob } from 'astro/loaders';

const reports = defineCollection({
  loader: glob({
    pattern: ['**/*.md', '!**/_*.md'],
    base: './src/content/reports',
  }),
});

export const collections = { reports };
