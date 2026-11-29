import 'package:flutter_test/flutter_test.dart';
import 'package:galatea_studio/src/database/database.dart';
import 'package:galatea_studio/src/ui/formula/formula_variables.dart';

void main() {
  // Names must match engine_go/internal/kernel/formulas/env_builder.go.
  test('editor offers the memory and Disc variables the engine defines', () {
    final cats = buildFormulaVariables(
      nutrients: [const Nutrient(id: 1, name: 'Water', color: 0, sortOrder: 0)],
      loci: [],
      characters: [
        const MorphologicalCharacter(
          id: 1,
          name: 'Size',
          isContinuous: true,
          defaultExpression: '0',
          sortOrder: 0,
        ),
      ],
      substrates: [
        const Substrate(
          id: 1,
          name: 'Sand',
          color: 0,
          isMixed: false,
          sortOrder: 0,
        ),
      ],
      stages: [],
      prototypes: [],
      customFunctions: [],
    );
    final names = {
      for (final c in cats)
        for (final v in c.variables) v.name,
    };
    expect(
      names,
      containsAll([
        'SizeDisc',
        'Contender_Size',
        'Contender_SizeDisc',
        'MemoryLastPerSand',
        'MemoryNumIntSand',
        'MemoryLastIntSourceWater',
        'MemoryNumPerSourceWater',
        'MemoryLastFeed_Water',
        'MemoryNumEgg_Die',
        'MemoryLastFight_Attack',
      ]),
    );
  });
}
