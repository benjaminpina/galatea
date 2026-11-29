import 'package:flutter_test/flutter_test.dart';
import 'package:galatea_studio/src/ui/formula/formula_classifier.dart';

void main() {
  // Same cases as TestIsConstantFormula in
  // engine_go/internal/kernel/formulas/analysis_test.go.
  final cases = <String, bool>{
    '': true,
    '0': true,
    '5': true,
    '3 + 4 * 2': true,
    'Max(3, 5)': true,
    'Round(2.7)': true,
    'Age': false,
    'Age > 100': false,
    'ReserveWater * 2': false,
    'Random()': false,
    'Random() * 10': false,
    'Dice(6)': false,
    'Max(Age, 5)': false,
    'Max(3, Random())': false,
    'If(Age > 5, 1, 0)': false,
    'If(1 > 0, 2, 3)': true,
    // Observed-agent variables introduced with item 4.
    'ContenderAge': false,
    'DynamicElementLevel * 2': false,
    '1e3 + 2.5e-2': true,
    'If(true, 1, 0)': true,
    '(1 + 2': false,
  };
  cases.forEach((formula, want) {
    test('isConstantFormula("$formula") == $want', () {
      expect(isConstantFormula(formula), want);
    });
  });

  group('custom functions', () {
    final custom = customFunctionDefs([
      (name: 'Sig', params: 'x, k', body: '1 / (1 + Pow(2.7, -k * x))'),
      (name: 'Noisy', params: 'x', body: 'x + Random()'),
      (name: 'UsesAge', params: '', body: 'Age * 2'),
      (name: 'Nested', params: 'x', body: 'Sig(x, 2)'),
      (name: 'Ignores', params: 'x', body: '5'),
      (name: 'Loop', params: 'x', body: 'Loop(x)'),
    ]);
    test('parameters are not variables', () {
      expect(isConstantFormula('Sig(3, 0.5)', custom), isTrue);
      expect(isConstantFormula('Nested(3)', custom), isTrue);
    });
    test('arguments are analyzed in the caller', () {
      expect(isConstantFormula('Sig(Age, 0.5)', custom), isFalse);
    });
    test('an argument the body does not use is dropped, as in the engine', () {
      expect(isConstantFormula('Ignores(Age)', custom), isTrue);
    });
    test('wrong argument count or self-reference is dynamic', () {
      expect(isConstantFormula('Sig(3)', custom), isFalse);
      expect(isConstantFormula('Loop(1)', custom), isFalse);
    });
    test('body stochastic or variable makes it dynamic', () {
      expect(isConstantFormula('Noisy(1)', custom), isFalse);
      expect(isConstantFormula('UsesAge()', custom), isFalse);
    });
  });
}
