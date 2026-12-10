// Flat (no gradients) light Shiki theme in the snorql palette:
// Ocean Deep ink, Sea Mist surfaces, Reef Teal accents.
import type { ThemeRegistration } from 'shiki'

export const snorqlLight: ThemeRegistration = {
  name: 'snorql-light',
  type: 'light',
  colors: {
    'editor.background': '#E9F3EF',
    'editor.foreground': '#26343B'
  },
  tokenColors: [
    { settings: { foreground: '#26343B', background: '#E9F3EF' } },
    { scope: ['comment', 'punctuation.definition.comment'], settings: { foreground: '#6B8088', fontStyle: 'italic' } },
    { scope: ['keyword', 'storage', 'storage.type', 'keyword.control', 'keyword.operator.new', 'keyword.operator.expression', 'keyword.operator.word'], settings: { foreground: '#176B69' } },
    { scope: ['string', 'string.quoted', 'string.template', 'punctuation.definition.string'], settings: { foreground: '#3B6E8F' } },
    { scope: ['constant.numeric', 'constant.language', 'constant.character', 'support.constant'], settings: { foreground: '#8A5A1F' } },
    { scope: ['entity.name.function', 'support.function', 'meta.function-call entity.name.function', 'entity.name.function.go'], settings: { foreground: '#102C38', fontStyle: 'bold' } },
    { scope: ['entity.name.type', 'support.type', 'support.class', 'entity.name.class', 'storage.type.go', 'entity.name.type.go'], settings: { foreground: '#0F4F4D' } },
    { scope: ['variable', 'variable.other', 'variable.parameter', 'meta.definition.variable'], settings: { foreground: '#26343B' } },
    { scope: ['variable.other.property', 'support.type.property-name', 'meta.object-literal.key', 'variable.other.object.property'], settings: { foreground: '#2B5C74' } },
    { scope: ['punctuation', 'meta.brace', 'keyword.operator', 'meta.separator'], settings: { foreground: '#5F7279' } },
    { scope: ['keyword.operator.snorql', 'support.function.operator.snorql'], settings: { foreground: '#176B69', fontStyle: 'bold' } },
    { scope: ['variable.parameter.path.snorql'], settings: { foreground: '#2B5C74' } },
    { scope: ['support.type.root.snorql'], settings: { foreground: '#26343B', fontStyle: 'bold' } },
    { scope: ['string.unquoted.value.snorql'], settings: { foreground: '#8A5A1F' } },
    { scope: ['keyword.control.method.snorql'], settings: { foreground: '#176B69', fontStyle: 'bold' } },
    { scope: ['string.path.snorql'], settings: { foreground: '#26343B' } },
    { scope: ['markup.heading'], settings: { foreground: '#26343B', fontStyle: 'bold' } },
    { scope: ['markup.inline.raw'], settings: { foreground: '#176B69' } }
  ]
}
