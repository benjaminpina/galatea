import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:file_picker/file_picker.dart';

import '../exchange/exporter.dart';
import '../exchange/importer.dart';
import '../providers/database_provider.dart';
import 'genetics/loci_list_screen.dart';
import 'nutrients/nutrient_list_screen.dart';
import 'ontogeny/stage_list_screen.dart';
import 'prototypes/prototype_list_screen.dart';
import 'substrates/substrate_list_screen.dart';
import 'environment/environment_editor_screen.dart';

/// Main workspace screen shown when a project is open.
class WorkspaceScreen extends ConsumerWidget {
  const WorkspaceScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final nutrients = ref.watch(nutrientsProvider);
    final substrates = ref.watch(substratesProvider);
    final loci = ref.watch(lociProvider);
    final stages = ref.watch(stagesProvider);
    final prototypes = ref.watch(prototypesProvider);
    final environments = ref.watch(environmentsProvider);

    return Scaffold(
      appBar: AppBar(
        title: const Text('Galatea Studio'),
        actions: [
          PopupMenuButton<String>(
            icon: const Icon(Icons.upload_file),
            tooltip: 'Export',
            onSelected: (value) => _export(context, ref, value),
            itemBuilder: (_) => const [
              PopupMenuItem(
                value: 'substrates',
                child: Text('Export Substrates'),
              ),
              PopupMenuItem(value: 'loci', child: Text('Export Loci')),
              PopupMenuItem(
                value: 'prototypes',
                child: Text('Export Prototypes'),
              ),
              PopupMenuItem(
                value: 'reproduction',
                child: Text('Export Reproduction'),
              ),
            ],
          ),
          PopupMenuButton<String>(
            icon: const Icon(Icons.download),
            tooltip: 'Import',
            onSelected: (value) => _import(context, ref, value),
            itemBuilder: (_) => const [
              PopupMenuItem(
                value: 'substrates',
                child: Text('Import Substrates'),
              ),
              PopupMenuItem(value: 'loci', child: Text('Import Loci')),
              PopupMenuItem(
                value: 'prototypes',
                child: Text('Import Prototypes'),
              ),
              PopupMenuItem(
                value: 'reproduction',
                child: Text('Import Reproduction'),
              ),
            ],
          ),
          IconButton(
            icon: const Icon(Icons.tune),
            tooltip: 'Project settings',
            onPressed: () => _showProjectSettingsDialog(context, ref),
          ),
          IconButton(
            icon: const Icon(Icons.close),
            tooltip: 'Close project',
            onPressed: () {
              ref.read(workspacePathProvider.notifier).state = null;
            },
          ),
        ],
      ),
      body: Padding(
        padding: const EdgeInsets.all(24),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              'Project Overview',
              style: Theme.of(context).textTheme.headlineSmall,
            ),
            const SizedBox(height: 24),
            Expanded(
              child: GridView.count(
                crossAxisCount: 3,
                mainAxisSpacing: 16,
                crossAxisSpacing: 16,
                childAspectRatio: 2.5,
                children: [
                  _SummaryCard(
                    icon: Icons.water_drop,
                    label: 'Nutrients',
                    count: nutrients.valueOrNull?.length ?? 0,
                    onTap: () => Navigator.push(
                      context,
                      MaterialPageRoute(
                        builder: (_) => const NutrientListScreen(),
                      ),
                    ),
                  ),
                  _SummaryCard(
                    icon: Icons.terrain,
                    label: 'Substrates',
                    count: substrates.valueOrNull?.length ?? 0,
                    onTap: () => Navigator.push(
                      context,
                      MaterialPageRoute(
                        builder: (_) => const SubstrateListScreen(),
                      ),
                    ),
                  ),
                  _SummaryCard(
                    icon: Icons.biotech,
                    label: 'Loci',
                    count: loci.valueOrNull?.length ?? 0,
                    onTap: () => Navigator.push(
                      context,
                      MaterialPageRoute(builder: (_) => const LociListScreen()),
                    ),
                  ),
                  _SummaryCard(
                    icon: Icons.timeline,
                    label: 'Stages',
                    count: stages.valueOrNull?.length ?? 0,
                    onTap: () => Navigator.push(
                      context,
                      MaterialPageRoute(
                        builder: (_) => const StageListScreen(),
                      ),
                    ),
                  ),
                  _SummaryCard(
                    icon: Icons.person,
                    label: 'Prototypes',
                    count: prototypes.valueOrNull?.length ?? 0,
                    onTap: () => Navigator.push(
                      context,
                      MaterialPageRoute(
                        builder: (_) => const PrototypeListScreen(),
                      ),
                    ),
                  ),
                  _SummaryCard(
                    icon: Icons.map,
                    label: 'Environments',
                    count: environments.valueOrNull?.length ?? 0,
                    onTap: () => _openMapEditor(context, ref),
                  ),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }

  void _export(BuildContext context, WidgetRef ref, String type) async {
    final db = ref.read(databaseProvider);
    if (db == null) return;

    final outputPath = await FilePicker.platform.saveFile(
      dialogTitle: 'Export $type',
      fileName: '${type}_export.json',
      type: FileType.custom,
      allowedExtensions: ['json'],
    );
    if (outputPath == null) return;

    final exporter = JsonExporter(db);
    switch (type) {
      case 'substrates':
        await exporter.exportSubstrates(outputPath);
      case 'loci':
        await exporter.exportLoci(outputPath);
      case 'prototypes':
        await exporter.exportPrototypes(outputPath);
      case 'reproduction':
        await exporter.exportReproduction(outputPath);
    }

    if (context.mounted) {
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(SnackBar(content: Text('Exported $type to $outputPath')));
    }
  }

  void _import(BuildContext context, WidgetRef ref, String type) async {
    final db = ref.read(databaseProvider);
    if (db == null) return;

    final result = await FilePicker.platform.pickFiles(
      dialogTitle: 'Import $type',
      type: FileType.custom,
      allowedExtensions: ['json'],
    );
    if (result == null || result.files.isEmpty) return;
    final filePath = result.files.single.path;
    if (filePath == null) return;

    final importer = JsonImporter(db);
    ImportResult importResult;
    switch (type) {
      case 'substrates':
        importResult = await importer.importSubstrates(filePath);
      case 'loci':
        importResult = await importer.importLoci(filePath);
      case 'prototypes':
        importResult = await importer.importPrototypes(filePath);
      case 'reproduction':
        importResult = await importer.importReproduction(filePath);
      default:
        return;
    }

    if (context.mounted) {
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(SnackBar(content: Text('Import: $importResult')));
    }
  }

  /// Project-wide engine settings. Today: the cap on perception radii.
  Future<void> _showProjectSettingsDialog(
    BuildContext context,
    WidgetRef ref,
  ) async {
    final dao = ref.read(projectInfoDaoProvider);
    if (dao == null) return;
    final info = await dao.get();
    if (!context.mounted) return;
    final capController = TextEditingController(
      text: '${info?.maxPerceptionRadius ?? 0}',
    );
    String? error;
    final saved = await showDialog<bool>(
      context: context,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setState) => AlertDialog(
          title: const Text('Project settings'),
          content: TextField(
            controller: capController,
            keyboardType: TextInputType.number,
            decoration: InputDecoration(
              labelText: 'Max perception radius (cells)',
              helperText:
                  '0 = no cap (grid diagonal). A larger radius, constant or '
                  'from a formula, is clipped to this value.',
              helperMaxLines: 3,
              errorText: error,
            ),
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(ctx, false),
              child: const Text('Cancel'),
            ),
            FilledButton(
              onPressed: () {
                final cells = int.tryParse(capController.text.trim());
                if (cells == null || cells < 0) {
                  setState(() => error = 'Enter a whole number >= 0');
                  return;
                }
                Navigator.pop(ctx, true);
              },
              child: const Text('Save'),
            ),
          ],
        ),
      ),
    );
    final cells = int.tryParse(capController.text.trim());
    capController.dispose();
    if (saved != true || cells == null) return;
    await dao.setMaxPerceptionRadius(cells);
  }

  void _openMapEditor(BuildContext context, WidgetRef ref) async {
    final envs = ref.read(environmentsProvider).valueOrNull;
    if (envs == null || envs.isEmpty) {
      // No environments yet — offer to create one.
      final created = await _showCreateEnvironmentDialog(context, ref);
      if (!created || !context.mounted) return;
      // Re-read after creation.
      final updatedEnvs = ref.read(environmentsProvider).valueOrNull;
      if (updatedEnvs == null || updatedEnvs.isEmpty) return;
      Navigator.push(
        context,
        MaterialPageRoute(
          builder: (_) =>
              EnvironmentEditorScreen(environmentId: updatedEnvs.last.id),
        ),
      );
      return;
    }

    if (envs.length == 1) {
      Navigator.push(
        context,
        MaterialPageRoute(
          builder: (_) => EnvironmentEditorScreen(environmentId: envs.first.id),
        ),
      );
    } else {
      // Multiple environments — let user choose or create new.
      final selected = await showDialog<int>(
        context: context,
        builder: (ctx) => SimpleDialog(
          title: const Text('Select Environment'),
          children: [
            ...envs.map(
              (env) => SimpleDialogOption(
                onPressed: () => Navigator.pop(ctx, env.id),
                child: Text('${env.name} (${env.width}×${env.height})'),
              ),
            ),
            const Divider(),
            SimpleDialogOption(
              onPressed: () => Navigator.pop(ctx, -1),
              child: const Text('+ Create new environment'),
            ),
          ],
        ),
      );
      if (selected == null || !context.mounted) return;
      if (selected == -1) {
        final created = await _showCreateEnvironmentDialog(context, ref);
        if (!created || !context.mounted) return;
        final updatedEnvs = ref.read(environmentsProvider).valueOrNull;
        if (updatedEnvs == null || updatedEnvs.isEmpty) return;
        Navigator.push(
          context,
          MaterialPageRoute(
            builder: (_) =>
                EnvironmentEditorScreen(environmentId: updatedEnvs.last.id),
          ),
        );
      } else {
        Navigator.push(
          context,
          MaterialPageRoute(
            builder: (_) => EnvironmentEditorScreen(environmentId: selected),
          ),
        );
      }
    }
  }

  Future<bool> _showCreateEnvironmentDialog(
    BuildContext context,
    WidgetRef ref,
  ) async {
    final nameController = TextEditingController(text: 'Environment 1');
    final widthController = TextEditingController(text: '50');
    final heightController = TextEditingController(text: '50');

    final result = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('Create Environment'),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            TextField(
              controller: nameController,
              decoration: const InputDecoration(labelText: 'Name'),
              autofocus: true,
            ),
            const SizedBox(height: 12),
            Row(
              children: [
                Expanded(
                  child: TextField(
                    controller: widthController,
                    decoration: const InputDecoration(labelText: 'Width'),
                    keyboardType: TextInputType.number,
                  ),
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: TextField(
                    controller: heightController,
                    decoration: const InputDecoration(labelText: 'Height'),
                    keyboardType: TextInputType.number,
                  ),
                ),
              ],
            ),
          ],
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx, false),
            child: const Text('Cancel'),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(ctx, true),
            child: const Text('Create'),
          ),
        ],
      ),
    );

    if (result != true) return false;

    final envDao = ref.read(environmentDaoProvider);
    if (envDao == null) return false;

    final name = nameController.text.trim().isEmpty
        ? 'Environment'
        : nameController.text.trim();
    final width = int.tryParse(widthController.text.trim()) ?? 50;
    final height = int.tryParse(heightController.text.trim()) ?? 50;

    await envDao.add(name, width.clamp(5, 500), height.clamp(5, 500), '');

    // Force provider refresh.
    ref.invalidate(environmentsProvider);
    // Small delay for the stream to emit.
    await Future.delayed(const Duration(milliseconds: 100));

    return true;
  }
}

class _SummaryCard extends StatelessWidget {
  const _SummaryCard({
    required this.icon,
    required this.label,
    required this.count,
    this.onTap,
  });

  final IconData icon;
  final String label;
  final int count;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    return Card(
      child: InkWell(
        onTap: onTap,
        borderRadius: BorderRadius.circular(12),
        child: Padding(
          padding: const EdgeInsets.all(16),
          child: Row(
            children: [
              Icon(
                icon,
                size: 36,
                color: Theme.of(context).colorScheme.primary,
              ),
              const SizedBox(width: 16),
              Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                mainAxisAlignment: MainAxisAlignment.center,
                children: [
                  Text(label, style: Theme.of(context).textTheme.titleMedium),
                  Text(
                    '$count defined',
                    style: Theme.of(context).textTheme.bodySmall,
                  ),
                ],
              ),
            ],
          ),
        ),
      ),
    );
  }
}
