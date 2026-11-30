import '../../database/database.dart';

/// A single variable available in formulas.
class FormulaVariable {
  const FormulaVariable(this.name, this.description);
  final String name;
  final String description;
}

/// A category of variables shown as a tab in the formula editor.
class VariableCategory {
  const VariableCategory(this.label, this.icon, this.variables);
  final String label;
  final String icon; // icon name for reference
  final List<FormulaVariable> variables;
}

/// Builds the complete list of available formula variables from the current
/// project data. Organized by category matching the legacy editor's tabs.
List<VariableCategory> buildFormulaVariables({
  required List<Nutrient> nutrients,
  required List<LociData> loci,
  required List<MorphologicalCharacter> characters,
  required List<Substrate> substrates,
  required List<Stage> stages,
  required List<Prototype> prototypes,
  required List<CustomFunction> customFunctions,
}) {
  final males = prototypes.where((p) => p.sex == 'M').toList();
  final females = prototypes.where((p) => p.sex == 'F').toList();

  return [
    // --- Time ---
    VariableCategory('Time', 'schedule', [
      const FormulaVariable('Cycles', 'Total simulation ticks elapsed'),
      const FormulaVariable('Age', 'Agent age in ticks'),
      const FormulaVariable(
        'CyclesInCurrentLifeStage',
        'Ticks in current stage',
      ),
      const FormulaVariable('CyclesOnSubstrate', 'Ticks on current substrate'),
      const FormulaVariable(
        'CyclesInCurrentInteraction',
        'Ticks in current interaction',
      ),
      const FormulaVariable(
        'NumLifeStage',
        'Current life stage number (1-based)',
      ),
      const FormulaVariable('IsAdult', 'True if agent is adult'),
      const FormulaVariable('IsMale', 'True if agent is male'),
      const FormulaVariable('IsFemale', 'True if agent is female'),
    ]),

    // --- Physiology (reserves) ---
    VariableCategory('Physiology', 'monitor_heart', [
      ...nutrients.map(
        (n) => FormulaVariable(
          'Reserve${n.name}',
          'Current ${n.name} reserve level',
        ),
      ),
    ]),

    // --- Genetics (ALL loci, always shown) ---
    VariableCategory('Genetics', 'biotech', [
      ...loci
          .where((l) => l.isContinuous)
          .map(
            (l) =>
                FormulaVariable('CL_${l.name}', 'Continuous locus: ${l.name}'),
          ),
      ...loci
          .where((l) => !l.isContinuous)
          .map(
            (l) => FormulaVariable('DL_${l.name}', 'Discrete locus: ${l.name}'),
          ),
      if (loci.isEmpty)
        const FormulaVariable('—', 'No genetic loci defined yet'),
    ]),

    // --- Morphology (characters, independent from loci) ---
    VariableCategory('Morphology', 'straighten', [
      ...characters.map(
        (c) => FormulaVariable(c.name, 'Morphological value: ${c.name}'),
      ),
      ...characters.map(
        (c) => FormulaVariable(
          '${c.name}Disc',
          'Morphological value of ${c.name}, as an integer',
        ),
      ),
      if (characters.isEmpty)
        const FormulaVariable('—', 'No morphological characters defined yet'),
    ]),

    // --- Reproduction ---
    const VariableCategory('Reproduction', 'child_care', [
      FormulaVariable('QuantityGametes', 'Available gametes'),
      FormulaVariable('QuantityFertilizedEggs', 'Fertilized eggs count'),
      FormulaVariable('QuantitySpermPacksStored', 'Stored sperm packs'),
      FormulaVariable('QuantityCarriedEggs', 'Eggs being carried'),
      FormulaVariable('Virginity', 'True if never mated (female)'),
    ]),

    // --- Memory ---
    // Same names as the engine (formulas/env_builder.go, memNames): for each
    // substrate, nutrient source and agent kind (stage or prototype) there are
    // Last/Num counters for perception (Per) and interaction (Int).
    VariableCategory('Memory', 'psychology', [
      ...[
        for (final s in substrates) s.name,
        for (final n in nutrients) 'Source${n.name}',
        for (final s in stages) s.name,
        for (final p in males) p.name,
        for (final p in females) p.name,
      ].expand(
        (e) => [
          FormulaVariable('MemoryLastPer$e', 'Last tick perceived $e'),
          FormulaVariable('MemoryNumPer$e', 'Times perceived $e'),
          FormulaVariable('MemoryLastInt$e', 'Last tick interacted with $e'),
          FormulaVariable('MemoryNumInt$e', 'Times interacted with $e'),
        ],
      ),
      // Behavior memory, one pair per behavior (world.BuildBehaviorNames).
      ...[
        'Move',
        'Rest',
        for (final n in nutrients) 'Feed_${n.name}',
        'Fight_Attack',
        'Fight_Defend',
        'Fight_Retreat',
        'Court_Display',
        'Court_Escalate',
        'Court_Accept',
        'Court_Reject',
        'Oviposit',
        'Egg_Survive',
        'Egg_Die',
        'Die',
        'Court_Copulate',
      ].expand(
        (b) => [
          FormulaVariable('MemoryLast$b', 'Last tick of behavior $b'),
          FormulaVariable('MemoryNum$b', 'Times of behavior $b'),
        ],
      ),
    ]),
    // --- Contender ---
    VariableCategory('Contender', 'groups', [
      const FormulaVariable('ContenderAge', 'Opponent age'),
      const FormulaVariable('ContenderIsMale', 'Opponent is male'),
      const FormulaVariable('ContenderIsFemale', 'Opponent is female'),
      ...characters.map(
        (c) => FormulaVariable(
          'Contender_${c.name}',
          'Opponent morphology: ${c.name}',
        ),
      ),
      ...characters.map(
        (c) => FormulaVariable(
          'Contender_${c.name}Disc',
          'Opponent morphology of ${c.name}, as an integer',
        ),
      ),
      ...loci
          .where((l) => l.isContinuous)
          .map(
            (l) => FormulaVariable(
              'ContenderCL_${l.name}',
              'Opponent genetic expression: ${l.name}',
            ),
          ),
    ]),

    // --- Dynamic Element ---
    const VariableCategory('Resource', 'water_drop', [
      FormulaVariable('DynamicElementLevel', 'Current resource level'),
      FormulaVariable('DynamicElementQuality', 'Resource quality'),
    ]),
  ];
}

/// Built-in functions available in the formula engine.
class BuiltInFunction {
  const BuiltInFunction(this.name, this.signature, this.description);
  final String name;
  final String signature;
  final String description;
}

const builtInFunctions = [
  // Random / Stochastic
  BuiltInFunction('Random', 'Random()', 'Uniform random [0, 1)'),
  BuiltInFunction('RandG', 'RandG(mean, stddev)', 'Gaussian random'),
  BuiltInFunction('Dice', 'Dice(faces)', 'Random integer 1..faces'),
  BuiltInFunction('RandInt', 'RandInt(min, max)', 'Random integer [min, max]'),
  BuiltInFunction('Bernoulli', 'Bernoulli(p)', '1 with probability p, else 0'),
  // Math
  BuiltInFunction('Max', 'Max(a, b)', 'Larger of two values'),
  BuiltInFunction('Min', 'Min(a, b)', 'Smaller of two values'),
  BuiltInFunction('Abs', 'Abs(x)', 'Absolute value'),
  BuiltInFunction('Sqrt', 'Sqrt(x)', 'Square root'),
  BuiltInFunction('Pow', 'Pow(base, exp)', 'Power'),
  BuiltInFunction('Log', 'Log(x)', 'Natural logarithm'),
  BuiltInFunction('Log10', 'Log10(x)', 'Base-10 logarithm'),
  BuiltInFunction('Round', 'Round(x)', 'Round to nearest integer'),
  BuiltInFunction('Floor', 'Floor(x)', 'Largest integer <= x'),
  BuiltInFunction('Ceil', 'Ceil(x)', 'Smallest integer >= x'),
  // Clamping / Interpolation
  BuiltInFunction('Clamp', 'Clamp(x, min, max)', 'Constrain to range'),
  BuiltInFunction(
    'Lerp',
    'Lerp(a, b, t)',
    'Linear interpolation (t: 0→a, 1→b)',
  ),
  // Activation / Threshold
  BuiltInFunction('Sigmoid', 'Sigmoid(x, k, x0)', 'Logistic sigmoid curve'),
  BuiltInFunction('Step', 'Step(x, threshold)', '0 if x<threshold, else 1'),
  // Conditional
  BuiltInFunction('If', 'If(cond, trueVal, falseVal)', 'Conditional value'),
];

/// Operators available for quick insertion.
class FormulaOperator {
  const FormulaOperator(this.symbol, this.label);
  final String symbol;
  final String label;
}

const formulaOperators = [
  FormulaOperator('+', 'Add'),
  FormulaOperator('-', 'Subtract'),
  FormulaOperator('*', 'Multiply'),
  FormulaOperator('/', 'Divide'),
  FormulaOperator('%', 'Modulo'),
  FormulaOperator('**', 'Power'),
  FormulaOperator('(', '('),
  FormulaOperator(')', ')'),
  FormulaOperator('==', 'Equal'),
  FormulaOperator('!=', 'Not equal'),
  FormulaOperator('>', 'Greater'),
  FormulaOperator('<', 'Less'),
  FormulaOperator('>=', '>='),
  FormulaOperator('<=', '<='),
  FormulaOperator('&&', 'AND'),
  FormulaOperator('||', 'OR'),
  FormulaOperator('!', 'NOT'),
  FormulaOperator('? :', 'Ternary'),
];
