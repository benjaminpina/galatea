import 'package:flutter_test/flutter_test.dart';
import 'package:galatea_studio/src/ui/environment/stage_cycles_check.dart';

void main() {
  test('growing accumulated cycles give no warning', () {
    expect(
      stageCyclesWarnings(const [
        StageCycles('Egg', '10'),
        StageCycles('Larva', '20'),
        StageCycles('Pupa', '40'),
      ]),
      isEmpty,
    );
  });

  test('the egg stage is not compared with the next stage', () {
    expect(
      stageCyclesWarnings(const [
        StageCycles('Egg', '100'),
        StageCycles('Larva', '20'),
      ]),
      isEmpty,
    );
  });

  test('a later stage that does not exceed the previous one warns', () {
    final w = stageCyclesWarnings(const [
      StageCycles('Egg', '10'),
      StageCycles('Larva', '50'),
      StageCycles('Pupa', '50'),
      StageCycles('Imago', '30'),
    ]);
    expect(w.length, 2);
    expect(w[0], contains('"Pupa"'));
    expect(w[1], contains('"Imago"'));
  });

  test('formulas and linked stages are skipped', () {
    expect(
      stageCyclesWarnings(const [
        StageCycles('Egg', '10'),
        StageCycles('Larva', '50'),
        StageCycles('A', 'Age + 5'),
        StageCycles('B', '20', linked: true),
      ]),
      isEmpty,
    );
  });
}
