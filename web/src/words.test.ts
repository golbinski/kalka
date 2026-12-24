// The app's words are the program's (testdata/language/words.json, which
// internal/blueprint/words_test.go compares with the keyword table).
import { describe, expect, it } from 'vitest'
import words from '../../testdata/language/words.json'
import { attentionText, CHANGE, CLASSES, KEYWORDS, tally } from './words'

describe('the words of the language', () => {
  it('has every keyword and class of the program, and no other', () => {
    expect(Object.keys(KEYWORDS).sort()).toEqual([...words.keywords].sort())
    expect(Object.keys(CHANGE).sort()).toEqual([...words.change].sort())
    expect(Object.keys(CLASSES).sort()).toEqual([...words.classes].sort())
  })

  it('counts questions apart', () => {
    expect(attentionText(4, 1)).toBe('4 places need attention · 1 question')
    expect(attentionText(1, 0)).toBe('1 place needs attention')
    expect(attentionText(0, 2)).toBe('2 questions')
    expect(attentionText(0, 0)).toBe('')
    expect(tally(['dropped', 'partly-reached', 'merged'])).toEqual({ places: 2, questions: 1 })
  })
})
