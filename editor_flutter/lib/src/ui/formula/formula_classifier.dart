/// Constant/dynamic classification of formulas for the editor.
///
/// Mirrors `Registry.IsConstantFormula` in
/// `engine_go/internal/kernel/formulas/analysis.go`. KEEP BOTH IN SYNC.
///
/// A formula is dynamic when it references a variable (an identifier that is
/// not a function callee) or calls a stochastic function. Constant formulas
/// are evaluated once by the engine; dynamic ones are evaluated per agent (or
/// per pair, for attractiveness and radius), which costs time on every tick.
library;

/// Built-in functions whose result changes between evaluations.
const stochasticFunctions = {'Random', 'RandG', 'Dice', 'RandInt', 'Bernoulli'};

/// Words that are operators or literals in the formula language, not variables.
const _reservedWords = {'true', 'false', 'nil', 'and', 'or', 'not', 'in'};

/// A user-defined function: `name(params) = body`.
class CustomFunctionDef {
  const CustomFunctionDef(this.params, this.body);
  final List<String> params;
  final String body;
}

/// Builds a custom function lookup from the DB rows (`params` is a
/// comma-separated string).
Map<String, CustomFunctionDef> customFunctionDefs(
  Iterable<({String name, String params, String body})> rows,
) {
  return {
    for (final r in rows)
      r.name: CustomFunctionDef(
        r.params
            .split(',')
            .map((p) => p.trim())
            .where((p) => p.isNotEmpty)
            .toList(),
        r.body,
      ),
  };
}

/// Returns true when [formula] always evaluates to the same value.
///
/// Custom functions are analyzed through their bodies. Their parameters are
/// not variables; the arguments, which appear in the caller's text, are
/// analyzed there. Unlike the engine, which substitutes arguments textually,
/// an argument that the body never uses still counts here, so the result can
/// be "dynamic" where the engine finds "constant". An unbalanced formula is
/// treated as dynamic, like a parse error in the engine.
bool isConstantFormula(
  String formula, [
  Map<String, CustomFunctionDef> customFunctions = const {},
]) {
  return _isConstant(formula, customFunctions, const {}, 0);
}

bool _isConstant(
  String formula,
  Map<String, CustomFunctionDef> custom,
  Set<String> params,
  int depth,
) {
  if (depth > 10) return false; // Circular reference.
  if (formula.trim().isEmpty) return true;
  if (!_balanced(formula)) return false;
  for (final t in _identifiers(formula)) {
    if (!t.isCallee) {
      if (_reservedWords.contains(t.name) || params.contains(t.name)) continue;
      return false;
    }
    if (stochasticFunctions.contains(t.name)) return false;
    final def = custom[t.name];
    if (def != null &&
        !_isConstant(def.body, custom, def.params.toSet(), depth + 1)) {
      return false;
    }
  }
  return true;
}

bool _balanced(String s) {
  var depth = 0;
  for (final c in s.codeUnits) {
    if (c == 0x28) depth++;
    if (c == 0x29 && --depth < 0) return false;
  }
  return depth == 0;
}

class _Ident {
  _Ident(this.name, this.isCallee);
  final String name;
  final bool isCallee;
}

final _tokenRe = RegExp(
  r'(\d+\.?\d*(?:[eE][+-]?\d+)?|\.\d+(?:[eE][+-]?\d+)?)' // number
  r'|([A-Za-z_][A-Za-z0-9_]*)', // identifier
);

/// Identifiers in [s], skipping numbers and names after a `.` (members).
List<_Ident> _identifiers(String s) {
  final out = <_Ident>[];
  for (final m in _tokenRe.allMatches(s)) {
    final name = m.group(2);
    if (name == null) continue;
    var before = m.start - 1;
    while (before >= 0 && s[before] == ' ') {
      before--;
    }
    if (before >= 0 && s[before] == '.') continue;
    var after = m.end;
    while (after < s.length && (s[after] == ' ' || s[after] == '\t')) {
      after++;
    }
    out.add(_Ident(name, after < s.length && s[after] == '('));
  }
  return out;
}
