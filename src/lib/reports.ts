export interface Category {
  slug: string;
  title: string;
  description: string;
}

export const categories: Category[] = [
  {
    slug: 'sql-injection',
    title: 'SQL Injection',
    description: 'Обход аутентификации, извлечение скрытых данных и перечисление структуры БД через UNION-атаки.',
  },
  {
    slug: 'xss',
    title: 'XSS (Cross-Site Scripting)',
    description: 'Reflected, stored и DOM-based XSS: HTML-контекст, атрибуты, JavaScript-строки и sink-функции.',
  },
  {
    slug: 'ctf-machines',
    title: 'CTF-машины / Boot2Root',
    description: 'Полные цепочки компрометации учебных машин: от разведки до получения прав root.',
  },
];

export function findCategory(slug: string): Category | undefined {
  return categories.find((c) => c.slug === slug);
}

export function reportTitle(body: string, fallback: string): string {
  const m = body.match(/^#\s+(.+)$/m);
  return m ? m[1].trim() : fallback;
}

export function reportSummary(body: string): string {
  const lines = body.split('\n');
  let inSection = false;
  let buf: string[] = [];

  for (const raw of lines) {
    const line = raw.trim();
    if (/^##\s+1\./.test(line)) {
      inSection = true;
      continue;
    }
    if (!inSection) continue;
    if (/^##\s+/.test(line)) break;

    if (!line) {
      if (buf.length) break;
      continue;
    }
    if (line.startsWith('#') || line.startsWith('|') || line.startsWith('```')) {
      if (buf.length) break;
      continue;
    }
    buf.push(line);
  }

  let text = buf.join(' ');
  text = text
    .replace(/\*\*(.+?)\*\*/g, '$1')
    .replace(/`(.+?)`/g, '$1')
    .replace(/\[(.+?)\]\(.+?\)/g, '$1')
    .replace(/\s+/g, ' ')
    .trim();

  if (text.length > 220) {
    text = text.slice(0, 217).replace(/\s+\S*$/, '') + '…';
  }
  return text;
}
