import { getCollection, type CollectionEntry } from 'astro:content';
import type { Locale } from './ui';

export type TopicEntry = CollectionEntry<'topics'>;

/** Topic files live in src/content/topics/<locale>/<module>.md. */
export async function getTopics(locale: Locale): Promise<TopicEntry[]> {
  const topics = await getCollection('topics', ({ id }) => id.startsWith(`${locale}/`));
  return topics.sort((a, b) => a.data.order - b.data.order);
}

/** Strip the locale prefix from an entry id to get its URL slug. */
export function topicSlug(entry: TopicEntry): string {
  return entry.id.replace(/^[^/]+\//, '');
}

export function topicUrl(base: string, locale: Locale, slug: string): string {
  return `${base}${locale}/topics/${slug}/`;
}
