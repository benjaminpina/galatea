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
/// Custom functions are macro-expanded exactly like the engine does
/// (`CustomFuncRegistry.Expand`): each call is replaced by the function body
/// with its parameters substituted by the arguments. An argument the body never
/// uses therefore disappears, as in the engine. A formula that cannot be
/// expanded (wrong argument count, unmatched parenthesis, circular reference)
/// or that has unbalanced parentheses is treated as dynamic, like a parse error
/// in the engine.
bool isConstantFormula(
  String formula, [
  Map<String, CustomFunctionDef> customFunctions = const {},
]) {
  final expanded = _expand(formula, customFunctions);
  if (expanded == null) return false;
  if (expanded.trim().isEmpty) return true;
  if (!_balanced(expanded)) return false;
  for (final t in _identifiers(expanded)) {
    if (!t.isCallee) {
      if (_reservedWords.contains(t.name)) continue;
      return false;
    }
    if (stochasticFunctions.contains(t.name)) return false;
  }
  return true;
}

const _maxExpandDepth = 10;

/// Macro-expands custom function calls. Returns null when it cannot.
String? _expand(String formula, Map<String, CustomFunctionDef> custom) {
  if (custom.isEmpty) return formula;
  var result = formula;
  for (var depth = 0; depth < _maxExpandDepth; depth++) {
    var changed = false;
    for (final entry in custom.entries) {
      final call = RegExp('\\b${RegExp.escape(entry.key)}\\s*\\(');
      final def = entry.value;
      var guard = 0;
      for (
        var m = call.firstMatch(result);
        m != null;
        m = call.firstMatch(result)
      ) {
        if (++guard > 1000) return null; // Self-reference.
        var pos = m.end;
        var parens = 1;
        while (pos < result.length && parens > 0) {
          if (result[pos] == '(') parens++;
          if (result[pos] == ')') parens--;
          pos++;
        }
        if (parens != 0) return null;
        final args = _splitArgs(result.substring(m.end, pos - 1));
        if (args.length != def.params.length) return null;
        result =
            '${result.substring(0, m.start)}'
            '(${_expandBody(def, args)})'
            '${result.substring(pos)}';
        changed = true;
      }
    }
    if (!changed) return result;
  }
  return null; // Possible circular reference.
}

List<String> _splitArgs(String s) {
  s = s.trim();
  if (s.isEmpty) return const [];
  final args = <String>[];
  var depth = 0;
  var start = 0;
  for (var i = 0; i < s.length; i++) {
    final c = s[i];
    if (c == '(') depth++;
    if (c == ')') depth--;
    if (c == ',' && depth == 0) {
      args.add(s.substring(start, i).trim());
      start = i + 1;
    }
  }
  args.add(s.substring(start).trim());
  return args;
}

/// Substitutes parameters by arguments, longest parameter name first and one
/// after another, as the engine does.
String _expandBody(CustomFunctionDef def, List<String> args) {
  final pairs = [
    for (var i = 0; i < def.params.length; i++) (def.params[i], args[i]),
  ]..sort((a, b) => b.$1.length.compareTo(a.$1.length));
  var result = def.body;
  for (final (param, arg) in pairs) {
    result = result.replaceAllMapped(
      RegExp('\\b${RegExp.escape(param)}\\b'),
      (_) => '($arg)',
    );
  }
  return result;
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
