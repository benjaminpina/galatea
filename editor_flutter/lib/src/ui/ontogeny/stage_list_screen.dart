import 'package:drift/drift.dart' hide Column;
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../database/database.dart';
import '../../providers/database_provider.dart';

/// Screen for managing immature life stages.
class StageListScreen extends ConsumerWidget {
  const StageListScreen({super.key, this.embedded = false});

  final bool embedded;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final stages = ref.watch(stagesProvider);

    final body = stages.when(
      data: (list) {
        if (list.isEmpty) {
          return const Center(
            child: Text('No stages defined. Tap + to add one.'),
          );
        }
        return ListView.builder(
          padding: const EdgeInsets.all(16),
          itemCount: list.length,
          itemBuilder: (context, index) => _StageTile(stage: list[index]),
        );
      },
      loading: () => const Center(child: CircularProgressIndicator()),
      error: (e, _) => Center(child: Text('Error: $e')),
    );

    if (embedded) {
      return Column(
        children: [
          Row(
            children: [
              const Expanded(
                child: Padding(
                  padding: EdgeInsets.symmetric(horizontal: 16, vertical: 8),
                  child: Text(
                    'Life Stages',
                    style: TextStyle(fontSize: 18, fontWeight: FontWeight.bold),
                  ),
                ),
              ),
              IconButton(
                icon: const Icon(Icons.add),
                tooltip: 'Add stage',
                onPressed: () => _showAddDialog(context, ref),
              ),
            ],
          ),
          Expanded(child: body),
        ],
      );
    }

    return Scaffold(
      appBar: AppBar(
        title: const Text('Life Stages'),
        actions: [
          IconButton(
            icon: const Icon(Icons.add),
            tooltip: 'Add stage',
            onPressed: () => _showAddDialog(context, ref),
          ),
        ],
      ),
      body: body,
    );
  }

  Future<void> _showAddDialog(BuildContext context, WidgetRef ref) async {
    final nameCtrl = TextEditingController();
    final cyclesCtrl = TextEditingController(text: '100');
    final cond1Ctrl = TextEditingController(text: '0');
    var cond1Op = '>';
    final cond1ValCtrl = TextEditingController(text: '0');
    var logicCyclesReqs = 'AND';

    final result = await showDialog<bool>(
      context: context,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setState) => AlertDialog(
          title: const Text('New Stage'),
          content: SingleChildScrollView(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                TextField(
                  controller: nameCtrl,
                  decoration: const InputDecoration(labelText: 'Name'),
                  autofocus: true,
                ),
                const SizedBox(height: 12),
                TextField(
                  controller: cyclesCtrl,
                  decoration: const InputDecoration(
                    labelText: 'Accumulated age (cycles formula)',
                  ),
                ),
                const SizedBox(height: 12),
                TextField(
                  controller: cond1Ctrl,
                  decoration: const InputDecoration(
                    labelText: 'Condition 1 formula',
                  ),
                ),
                const SizedBox(height: 8),
                Row(
                  children: [
                    Expanded(
                      child: DropdownButtonFormField<String>(
                        initialValue: cond1Op,
                        decoration: const InputDecoration(
                          labelText: 'Operator',
                        ),
                        items: const [
                          DropdownMenuItem(value: '>', child: Text('>')),
                          DropdownMenuItem(value: '>=', child: Text('>=')),
                          DropdownMenuItem(value: '<', child: Text('<')),
                          DropdownMenuItem(value: '<=', child: Text('<=')),
                          DropdownMenuItem(value: '==', child: Text('==')),
                          DropdownMenuItem(value: '!=', child: Text('!=')),
                        ],
                        onChanged: (v) => setState(() => cond1Op = v ?? '>'),
                      ),
                    ),
                    const SizedBox(width: 8),
                    Expanded(
                      child: TextField(
                        controller: cond1ValCtrl,
                        decoration: const InputDecoration(
                          labelText: 'Threshold',
                        ),
                        keyboardType: TextInputType.number,
                      ),
                    ),
                  ],
                ),
                const SizedBox(height: 12),
                DropdownButtonFormField<String>(
                  initialValue: logicCyclesReqs,
                  decoration: const InputDecoration(
                    labelText: 'Cycles ↔ Requirements logic',
                  ),
                  items: const [
                    DropdownMenuItem(value: 'AND', child: Text('AND')),
                    DropdownMenuItem(value: 'OR', child: Text('OR')),
                  ],
                  onChanged: (v) =>
                      setState(() => logicCyclesReqs = v ?? 'AND'),
                ),
              ],
            ),
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(ctx, false),
              child: const Text('Cancel'),
            ),
            FilledButton(
              onPressed: () => Navigator.pop(ctx, true),
              child: const Text('Add'),
            ),
          ],
        ),
      ),
    );

    if (result != true) return;
    final name = nameCtrl.text.trim();
    if (name.isEmpty) return;

    final dao = ref.read(stageDaoProvider);
    if (dao == null) return;

    final existing = await dao.getAll();
    await dao.add(
      StagesCompanion.insert(
        name: name,
        sortOrder: Value(existing.length + 1),
        cyclesFormula: Value(cyclesCtrl.text.trim()),
        condition1Formula: Value(cond1Ctrl.text.trim()),
        condition1Op: Value(cond1Op),
        condition1Value: Value(double.tryParse(cond1ValCtrl.text) ?? 0),
        logicCyclesReqs: Value(logicCyclesReqs),
      ),
    );
  }
}

class _StageTile extends ConsumerWidget {
  const _StageTile({required this.stage});

  final Stage stage;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    return Card(
      child: ListTile(
        leading: CircleAvatar(
          backgroundColor: Color(stage.color),
          child: Text(
            '${stage.sortOrder}',
            style: const TextStyle(color: Colors.white),
          ),
        ),
        title: Text(stage.name),
        subtitle: Text(
          'Cycles: ${stage.cyclesFormula} | '
          'Logic: ${stage.logicCyclesReqs}',
        ),
        trailing: IconButton(
          icon: const Icon(Icons.delete, size: 20),
          onPressed: () async {
            final dao = ref.read(stageDaoProvider);
            await dao?.remove(stage.id);
          },
        ),
      ),
    );
  }
}
