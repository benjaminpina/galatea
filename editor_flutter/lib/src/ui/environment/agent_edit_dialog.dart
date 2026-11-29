import 'package:drift/drift.dart' hide Column;
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../../database/database.dart';
import '../../providers/database_provider.dart';
import 'editor_state.dart';

/// Full-screen dialog for editing a placed (initial) agent.
///
/// Only what the engine reads is editable: name, kind (adult from a prototype,
/// or immature from a stage) and age. Orientation, reproductive state,
/// per-agent reserves and initial memory are stored by the database schema but
/// the engine does not read them yet, so they are not offered here. Initial
/// reserves come from the metabolism initial formulas.
class AgentEditDialog extends ConsumerStatefulWidget {
  const AgentEditDialog({super.key, required this.agent});

  final PlacedAgent agent;

  @override
  ConsumerState<AgentEditDialog> createState() => _AgentEditDialogState();
}

class _AgentEditDialogState extends ConsumerState<AgentEditDialog> {
  late TextEditingController _nameCtrl;
  late TextEditingController _ageCtrl;

  /// An adult has a prototype and no stage. An immature agent has a stage and
  /// no prototype. The engine gives the prototype priority when both are set,
  /// so the dialog never saves both.
  late bool _isAdult;
  int? _prototypeId;
  int? _stageId;

  @override
  void initState() {
    super.initState();
    final a = widget.agent;
    _nameCtrl = TextEditingController(text: a.name);
    _ageCtrl = TextEditingController(text: '${a.age}');
    _isAdult = a.prototypeId != null || a.stageId == null;
    _prototypeId = a.prototypeId;
    _stageId = a.stageId;
  }

  @override
  void dispose() {
    _nameCtrl.dispose();
    _ageCtrl.dispose();
    super.dispose();
  }

  Future<void> _save(List<Prototype> prototypes, List<Stage> stages) async {
    final db = ref.read(databaseProvider);
    if (db == null) return;
    final proto = _isAdult
        ? prototypes.where((p) => p.id == _prototypeId).firstOrNull
        : null;
    final stage = _isAdult
        ? null
        : stages.where((s) => s.id == _stageId).firstOrNull;
    await (db.update(
      db.environmentAgents,
    )..where((t) => t.id.equals(widget.agent.id))).write(
      EnvironmentAgentsCompanion(
        name: Value(_nameCtrl.text.trim()),
        age: Value(int.tryParse(_ageCtrl.text.trim()) ?? 0),
        // Sex comes from the prototype; immature agents have none yet.
        sex: Value(proto?.sex ?? 'U'),
        prototypeId: Value(proto?.id),
        stageId: Value(stage?.id),
      ),
    );
    if (mounted) Navigator.pop(context, true);
  }

  @override
  Widget build(BuildContext context) {
    final prototypes = ref.watch(prototypesProvider).valueOrNull ?? [];
    final stages = ref.watch(stagesProvider).valueOrNull ?? [];

    // Preselect the first option so the dropdown always has a valid value.
    if (_isAdult && prototypes.every((p) => p.id != _prototypeId)) {
      _prototypeId = prototypes.firstOrNull?.id;
    }
    if (!_isAdult && stages.every((s) => s.id != _stageId)) {
      _stageId = stages.firstOrNull?.id;
    }
    final proto = prototypes.where((p) => p.id == _prototypeId).firstOrNull;
    final canSave = _isAdult ? proto != null : _stageId != null;

    return Scaffold(
      appBar: AppBar(
        title: Text('Edit Agent: ${widget.agent.name}'),
        actions: [
          FilledButton.icon(
            onPressed: canSave ? () => _save(prototypes, stages) : null,
            icon: const Icon(Icons.save, size: 18),
            label: const Text('Save'),
          ),
          const SizedBox(width: 8),
        ],
      ),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          Text('Identity', style: Theme.of(context).textTheme.titleMedium),
          const SizedBox(height: 8),
          TextField(
            controller: _nameCtrl,
            decoration: const InputDecoration(labelText: 'Name'),
          ),
          const SizedBox(height: 12),
          SegmentedButton<bool>(
            segments: const [
              ButtonSegment(
                value: true,
                label: Text('Adult (prototype)'),
                icon: Icon(Icons.person),
              ),
              ButtonSegment(
                value: false,
                label: Text('Immature (stage)'),
                icon: Icon(Icons.egg_alt),
              ),
            ],
            selected: {_isAdult},
            onSelectionChanged: (v) => setState(() => _isAdult = v.first),
          ),
          const SizedBox(height: 12),
          if (_isAdult) ...[
            DropdownButtonFormField<int>(
              key: const ValueKey('prototype'),
              initialValue: _prototypeId,
              decoration: const InputDecoration(labelText: 'Prototype'),
              items: [
                for (final p in prototypes)
                  DropdownMenuItem(
                    value: p.id,
                    child: Text('${p.name} (${p.sex})'),
                  ),
              ],
              onChanged: (v) => setState(() => _prototypeId = v),
            ),
            const SizedBox(height: 8),
            Text(
              'Sex: ${switch (proto?.sex) {
                'M' => 'Male',
                'F' => 'Female',
                _ => '—',
              }} (from prototype)',
              style: Theme.of(context).textTheme.bodySmall,
            ),
          ] else
            DropdownButtonFormField<int>(
              key: const ValueKey('stage'),
              initialValue: _stageId,
              decoration: const InputDecoration(
                labelText: 'Stage (no sex until it matures)',
              ),
              items: [
                for (final s in stages)
                  DropdownMenuItem(value: s.id, child: Text(s.name)),
              ],
              onChanged: (v) => setState(() => _stageId = v),
            ),
          const SizedBox(height: 16),
          Text('Time', style: Theme.of(context).textTheme.titleMedium),
          const SizedBox(height: 8),
          TextField(
            controller: _ageCtrl,
            keyboardType: TextInputType.number,
            decoration: const InputDecoration(labelText: 'Age (ticks)'),
          ),
          const SizedBox(height: 24),
          Text(
            'Initial reserves come from the metabolism initial formulas. '
            'Orientation, reproductive state and initial memory are not '
            'simulated, so they are not editable.',
            style: Theme.of(context).textTheme.bodySmall?.copyWith(
              color: Theme.of(context).colorScheme.outline,
            ),
          ),
        ],
      ),
    );
  }
}
