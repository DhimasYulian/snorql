// TextMate grammar for snorql query strings (```qs fences), e.g.
//   GET /articles?filters[title][$containsi]=go&sort[0]=views:desc
import type { LanguageRegistration } from 'shiki'

export const snorqlQs: LanguageRegistration = {
  name: 'qs',
  aliases: ['snorqlqs', 'querystring'],
  scopeName: 'source.snorqlqs',
  patterns: [
    { match: '^(GET|HEAD|POST|QUERY)\\b', name: 'keyword.control.method.snorql' },
    { match: '(?<=^(?:GET|HEAD|POST|QUERY) )[^?\\s]+', name: 'string.path.snorql' },
    { match: '\\b(?:filters|fields|sort|groupBy|aggregations|pagination|populate)(?=\\[|=)', name: 'support.type.root.snorql' },
    { match: '\\$[A-Za-z]+', name: 'keyword.operator.snorql' },
    { match: '(?<=\\[)(?!\\$)[^\\[\\]]+(?=\\])', name: 'variable.parameter.path.snorql' },
    { match: '[\\[\\]]', name: 'punctuation.bracket.snorql' },
    { begin: '=', beginCaptures: { 0: { name: 'keyword.operator.assignment.snorql' } }, end: '(?=&|$|\\s)', contentName: 'string.unquoted.value.snorql' },
    { match: '[?&]', name: 'punctuation.separator.snorql' },
    { match: '^\\s*#.*$', name: 'comment.line.snorql' }
  ],
  repository: {}
}
