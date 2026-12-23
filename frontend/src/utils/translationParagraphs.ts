// Normalize RSS fragments into paragraphs without separating inline emphasis or links.
export function wrapOrphanedTextNodes(container: Element): void {
  const inlineTags = new Set([
    'A',
    'SPAN',
    'STRONG',
    'EM',
    'B',
    'I',
    'U',
    'S',
    'SMALL',
    'SUB',
    'SUP',
    'BR',
    'CODE',
    'KBD',
    'MARK',
    'ABBR',
    'TIME',
    'DEL',
    'INS',
    'CITE',
    'Q',
  ]);
  // todoku v0.3.8：<span> の中に段落（<p>）が入っている記事（FcInterNews など）がある。
  // そういう <span> を文の一部として新しい <p> で包むと、記事全体が1つの段落として訳され、
  // 段落が1つの塊になっていた。中に段落などがある要素は、文の一部ではなく入れ物として扱う。
  const blockInside =
    'p,div,section,article,h1,h2,h3,h4,h5,h6,ul,ol,li,table,blockquote,figure,pre,dl';
  const isInline = (node: ChildNode): boolean =>
    node instanceof Element && inlineTags.has(node.tagName) && !node.querySelector(blockInside);
  const blocks = [
    container,
    ...Array.from(container.querySelectorAll('div,section,article')),
    ...Array.from(
      container.querySelectorAll('span,a,strong,em,b,i,u,small,mark,ins,del,q,cite')
    ).filter((el) => el.querySelector(blockInside)),
  ];
  for (const block of blocks) {
    if (block.closest('pre,code,kbd,.katex,.translation-text')) continue;
    let run: ChildNode[] = [];
    const flush = () => {
      if (run.some((node) => node.textContent?.trim())) {
        const paragraph = document.createElement('p');
        block.insertBefore(paragraph, run[0]);
        run.forEach((node) => paragraph.appendChild(node));
      }
      run = [];
    };
    for (const node of Array.from(block.childNodes)) {
      if (node.nodeType === Node.TEXT_NODE || isInline(node)) {
        run.push(node);
      } else {
        flush();
      }
    }
    flush();
  }
}
