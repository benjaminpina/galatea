import 'package:flutter/material.dart';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../../providers/database_provider.dart';
import 'formula_classifier.dart';
import 'formula_editor_dialog.dart';

/// A text field specialized for formula input. Tapping it opens the
/// full formula editor dialog. Shows the current formula value and a
/// small icon indicating it's formula-editable.
class FormulaField extends ConsumerWidget {
  const FormulaField({
    super.key,
    required this.value,
    required this.onChanged,
    this.label,
    this.title,
    this.showKind = false,
  });

  /// Current formula string.
  final String value;

  /// Called when the formula is changed via the editor dialog.
  final ValueChanged<String> onChanged;

  /// Optional label shown above the field.
  final String? label;

  /// Title shown in the formula editor dialog.
  final String? title;

  /// Shows whether the formula is constant (evaluated once) or dynamic
  /// (evaluated per agent on every tick). Meant for attractiveness, radius and
  /// interaction formulas, where the difference decides simulation cost.
  final bool showKind;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final scheme = Theme.of(context).colorScheme;
    Widget? suffix = Icon(Icons.functions, size: 16, color: scheme.primary);
    if (showKind) {
      final funcs = ref.watch(customFunctionsProvider).valueOrNull ?? [];
      final isConst = isConstantFormula(
        value,
        customFunctionDefs(
          funcs.map((f) => (name: f.name, params: f.params, body: f.body)),
        ),
      );
      suffix = _KindIcon(isConstant: isConst);
    }

    return InkWell(
      onTap: () => _openEditor(context),
      borderRadius: BorderRadius.circular(6),
      child: InputDecorator(
        decoration: InputDecoration(
          labelText: label,
          labelStyle: const TextStyle(fontSize: 12),
          isDense: true,
          contentPadding: const EdgeInsets.symmetric(
            horizontal: 10,
            vertical: 8,
          ),
          border: const OutlineInputBorder(),
          suffixIcon: suffix,
        ),
        child: Text(
          value.isEmpty ? '0' : value,
          style: TextStyle(
            fontSize: 12,
            fontFamily: 'monospace',
            color: scheme.onSurface,
          ),
          overflow: TextOverflow.ellipsis,
        ),
      ),
    );
  }

  Future<void> _openEditor(BuildContext context) async {
    final result = await showFormulaEditor(
      context,
      initialFormula: value,
      title: title ?? label ?? 'Formula Editor',
    );
    if (result != null) {
      onChanged(result);
    }
  }
}

/// Icon showing whether a formula is constant or dynamic. Icon only, so it
/// fits in the narrow cells of the interaction grids.
class _KindIcon extends StatelessWidget {
  const _KindIcon({required this.isConstant});

  final bool isConstant;

  @override
  Widget build(BuildContext context) {
    return Tooltip(
      message: isConstant
          ? 'Constant: evaluated once, no per-agent cost.'
          : 'Dynamic: uses variables or random functions, so it is evaluated '
                'per agent on every tick.',
      child: Icon(
        isConstant ? Icons.lock_outline : Icons.bolt,
        size: 16,
        color: isConstant ? Colors.green : Colors.orange,
      ),
    );
  }
}
