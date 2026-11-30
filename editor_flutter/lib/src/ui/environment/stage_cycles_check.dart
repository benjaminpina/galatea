/// Check of the accumulated-age semantics of stage cycles.
///
/// The engine compares each stage's cycles formula with the agent's
/// ACCUMULATED age (legacy `Agente.Edad`), not with the time spent in the stage.
/// The first stage is the egg and is measured with the egg's own age, so only
/// the stages after it must have growing values.
library;

/// A stage reduced to what the check needs.
class StageCycles {
  const StageCycles(this.name, this.formula, {this.linked = false});

  final String name;
  final String formula;

  /// True when the stage is linked to a prototype (a branch, not a step in the
  /// sequence), so it is not compared with its neighbours.
  final bool linked;
}

/// Returns one warning per consecutive pair of constant (numeric) cycles where
/// the later stage does not exceed the earlier one. [stages] must be in
/// ontogeny order. Non-numeric (formula) values and linked stages are skipped.
List<String> stageCyclesWarnings(List<StageCycles> stages) {
  final warnings = <String>[];
  // Index 0 is the egg stage: its cycles use the egg age, a separate clock.
  for (var i = 2; i < stages.length; i++) {
    final prev = stages[i - 1];
    final cur = stages[i];
    if (prev.linked || cur.linked) continue;
    final p = double.tryParse(prev.formula.trim());
    final c = double.tryParse(cur.formula.trim());
    if (p == null || c == null) continue;
    if (c <= p) {
      warnings.add(
        '"${cur.name}" has ${cur.formula.trim()} cycles but the previous '
        'stage "${prev.name}" has ${prev.formula.trim()}. Cycles are the '
        "agent's accumulated age, so each stage needs a larger value than the "
        'one before.',
      );
    }
  }
  return warnings;
}
