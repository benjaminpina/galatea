import 'dart:io';

import 'package:drift/drift.dart';
import 'package:drift/native.dart';
import 'package:path/path.dart' as p;

import 'daos.dart';
import 'tables.dart';

part 'database.g.dart';

@DriftDatabase(
  tables: [
    ProjectInfo,
    Nutrients,
    Substrates,
    SubstrateCompositions,
    Loci,
    MorphologicalCharacters,
    Stages,
    StageNutrientRequirements,
    StageTendencies,
    Prototypes,
    PrototypeMorphology,
    PrototypeTendencies,
    PrototypeCombat,
    PrototypeCourtship,
    PrototypeAssignmentCriteria,
    Environments,
    SubstrateMapRows,
    EnvironmentSources,
    EnvironmentOvipositionSites,
    EnvironmentAgents,
    EnvironmentAgentReserves,
    EnvironmentAgentMemory,
    Metabolism,
    BehaviorCosts,
    FeedingGains,
    SubstrateVelocities,
    Reproduction,
    GameteCosts,
    InteractionSubstrates,
    AttractivenessSubstrates,
    InteractionSources,
    AttractivenessSources,
    InteractionOvipositionSites,
    AttractivenessOvipositionSites,
    InteractionAgents,
    AttractivenessAgents,
    MemoryInfluence,
    OvipositionSiteConfig,
    CustomFunctions,
  ],
  daos: [
    ProjectInfoDao,
    NutrientDao,
    SubstrateDao,
    LocusDao,
    CharacterDao,
    StageDao,
    PrototypeDao,
    EnvironmentDao,
  ],
)
class AppDatabase extends _$AppDatabase {
  AppDatabase(String dbPath) : super(_openConnection(dbPath));

  // For testing with in-memory database.
  AppDatabase.memory() : super(NativeDatabase.memory());
  // For tests that open a prepared database (e.g. a migration from an older version).
  AppDatabase.forTesting(super.executor);

  // DEVELOPMENT POLICY: the schema is NOT versioned during development.
  // It stays at version 1 and every structural change is treated as a brand
  // new initial schema. There are no migrations. When the schema changes,
  // simply delete the old project files and create new ones. Proper version
  // control and migrations will be added once the schema stabilizes for release.
  @override
  int get schemaVersion => 5;

  @override
  MigrationStrategy get migration => MigrationStrategy(
    onCreate: (Migrator m) async {
      await m.createAll();
    },
    onUpgrade: (Migrator m, int from, int to) async {
      if (from < 2) {
        // Egg viability weights per oviposition site.
        await m.addColumn(
          environmentOvipositionSites,
          environmentOvipositionSites.eggSurviveFormula,
        );
        await m.addColumn(
          environmentOvipositionSites,
          environmentOvipositionSites.eggDieFormula,
        );
      }
      if (from < 3) {
        // Project-wide cap on perception radii (0 = none).
        await m.addColumn(projectInfo, projectInfo.maxPerceptionRadius);
      }
      if (from < 4) {
        // Oviposition-site rows of the interaction matrices. The engine may
        // have created these tables already (storage.ensureTables), so create
        // them only when missing.
        await _createIfMissing(m, interactionOvipositionSites);
        await _createIfMissing(m, attractivenessOvipositionSites);
      }
      if (from < 5) {
        // Optional random seed. The engine may have added the column already
        // (storage.ensureColumns), so add it only when missing.
        final cols = await customSelect('PRAGMA table_info(project_info)').get();
        if (!cols.any((r) => r.read<String>('name') == 'seed')) {
          await m.addColumn(projectInfo, projectInfo.seed);
        }
      }
    },
    beforeOpen: (details) async {
      await customStatement('PRAGMA foreign_keys = ON');
      await customStatement('PRAGMA journal_mode = WAL');
      await customStatement('PRAGMA synchronous = NORMAL');
    },
  );

  Future<void> _createIfMissing(Migrator m, TableInfo table) async {
    final exists = await customSelect(
      "SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = ?",
      variables: [Variable.withString(table.actualTableName)],
    ).get();
    if (exists.isEmpty) await m.createTable(table);
  }
}

LazyDatabase _openConnection(String dbPath) {
  return LazyDatabase(() async {
    final dir = Directory(p.dirname(dbPath));
    if (!await dir.exists()) {
      await dir.create(recursive: true);
    }
    final file = File(dbPath);
    return NativeDatabase.createInBackground(file);
  });
}
