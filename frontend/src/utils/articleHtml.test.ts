import { describe, expect, it } from 'vitest';
import { sanitizeArticleHTML } from './articleHtml';
import { withLazyImages } from './lazyImages';

describe('article HTML rendering boundary', () => {
  it.each([
    '<p>safe</p><p><noscript></p><img src=x onerror="alert(1)"></noscript></p>',
    '<noscript><p title="</noscript><img src=x onerror=alert(1)>">',
    '<img src=x ONERROR=alert(1)><details open ontoggle=alert(1)>text</details>',
    '<a href="java&#x73;cript:alert(1)">link</a><object data="x"></object><embed src="x">',
    '<svg><foreignObject><img src=x onerror=alert(1)></foreignObject></svg>',
    '<math><mtext><table><mglyph><style><!--</style><img title="--><img src=x onerror=alert(1)>">',
    '<iframe src="https://evil.example" srcdoc="<script>alert(1)</script>"></iframe>',
  ])('blocks active content through template and rendered DOM reparsing: %s', (html) => {
    const prepared = withLazyImages(html);
    const body = document.createElement('div');
    body.innerHTML = sanitizeArticleHTML(prepared);
    expect(body.querySelector('script, noscript, iframe, object, embed, svg, style')).toBeNull();
    for (const element of body.querySelectorAll('*')) {
      for (const attr of element.attributes) {
        expect(attr.name).not.toMatch(/^on/i);
        expect(attr.value).not.toMatch(/^\s*javascript:/i);
      }
    }
  });

  it('preserves reader formatting, math, lazy images and sandboxed video embeds', () => {
    const html = sanitizeArticleHTML(
      '<pre><code class="language-go">x</code></pre><math><mi>x</mi></math><img src="https://example.org/a.jpg" loading="lazy"><iframe src="https://www.youtube.com/embed/123" srcdoc="bad" sandbox="allow-top-navigation"></iframe>'
    );
    expect(html).toContain('class="language-go"');
    expect(html).toContain('<math><mi>x</mi></math>');
    expect(html).toContain('loading="lazy"');
    expect(html).toContain('referrerpolicy="no-referrer"');
    expect(html).toContain('sandbox="allow-scripts allow-same-origin allow-presentation"');
    expect(html).not.toContain('srcdoc');
    expect(html).not.toContain('allow-top-navigation');
    expect(sanitizeArticleHTML(html)).toBe(html);
  });

  it('rejects lookalike video hosts and unsafe protocols', () => {
    expect(
      sanitizeArticleHTML(
        '<iframe src="https://youtube.com.evil.example/embed/x"></iframe><iframe src="javascript:alert(1)"></iframe>'
      )
    ).toBe('');
  });

  it('omits the featured Bilibili video from the body and disables autoplay on remaining embeds', () => {
    const featured =
      'https://www.bilibili.com/blackboard/html5mobileplayer.html?bvid=BV123&cid=undefined';
    const player = 'https://player.bilibili.com/player.html?bvid=BV123';
    const prepared = withLazyImages(
      `<iframe src="${player}&amp;autoplay=1"></iframe><p>Keep this</p>` +
        `<iframe src="${player}&amp;p=2&amp;autoplay=1" allow="autoplay"></iframe>` +
        '<iframe src="https://www.youtube.com/embed/123"></iframe>',
      featured
    );
    const body = document.createElement('template');
    body.innerHTML = sanitizeArticleHTML(prepared);
    const frames = Array.from(body.content.querySelectorAll('iframe'));
    expect(frames.map((frame) => frame.getAttribute('src'))).toEqual([
      `${player}&p=2&autoplay=0`,
      'https://www.youtube.com/embed/123',
    ]);
    expect(frames[0].getAttribute('allow')).toBe("autoplay 'none'");
    expect(body.content.textContent).toBe('Keep this');
  });
});

// todoku v0.2.5：配信に入っている「続きを読む」を出さない
describe('read-more links', () => {
  it('removes standalone read-more links and their empty paragraphs', () => {
    const html = sanitizeArticleHTML(
      '<p>Texto.</p><p><a href="https://as.com/x" target="_blank">Seguir leyendo</a></p><img src="https://img.example/a.jpg">' +
        '<p><a href="https://www.mundodeportivo.com/y">Leer más</a></p>' +
        '<p>Testo <a href="https://x.it">Continua a leggere »</a></p>' +
        '<p><a class="more-link" href="https://w.example/z">Continue reading <span>Title</span></a></p>'
    );
    expect(html).not.toMatch(/Seguir leyendo|Leer más|Continua a leggere|Continue reading/);
    expect(html).toContain('<p>Texto.</p>');
    expect(html).toContain('Testo');
    expect(html).toContain('<img');
    expect(html).not.toContain('<p></p>');
  });
  it('keeps ordinary links', () => {
    const html = sanitizeArticleHTML('<p>Lee <a href="https://as.com/a">la entrevista con Flick</a> aquí.</p>');
    expect(html).toContain('la entrevista con Flick');
  });
});

describe('loading notices of stacked pages', () => {
  it('removes "Cargando siguiente contenido..." saved by older versions', () => {
    const html = sanitizeArticleHTML(
      '<p>Texto del artículo.</p><p> Mostrar comentarios </p><p id="infinite-loading">Cargando siguiente contenido...\n</p>'
    );
    expect(html).toContain('Texto del artículo.');
    expect(html).not.toMatch(/Cargando siguiente|Mostrar comentarios/);
  });
});
