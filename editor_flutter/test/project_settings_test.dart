import 'package:drift/native.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:galatea_studio/src/database/daos.dart';
import 'package:galatea_studio/src/database/database.dart';
import 'package:galatea_studio/src/providers/database_provider.dart';
import 'package:galatea_studio/src/ui/workspace_screen.dart';
import 'package:sqlite3/sqlite3.dart' as sql;

void main() {
  group('Drift migration v2 -> v3 (max_perception_radius)', () {
    // project_info as it was at schema version 2: no max_perception_radius.
    Future<AppDatabase> v2() async {
      final raw = sql.sqlite3.openInMemory();
      raw.execute('''
        CREATE TABLE project_info (
          id INTEGER NOT NULL CHECK (id = 1),
          name TEXT NOT NULL,
          description TEXT NOT NULL DEFAULT '',
          created_at TEXT NOT NULL DEFAULT (datetime('now')),
          updated_at TEXT NOT NULL DEFAULT (datetime('now')),
          PRIMARY KEY (id)
        );
        INSERT INTO project_info (id, name) VALUES (1, 'Old');
        PRAGMA user_version = 2;
      ''');
      return AppDatabase.forTesting(NativeDatabase.opened(raw));
    }

    test('adds the column with default 0 and keeps the row', () async {
      final db = await v2();
      addTearDown(db.close);
      final dao = ProjectInfoDao(db);
      final info = (await dao.get())!;
      expect(info.name, 'Old');
      expect(info.maxPerceptionRadius, 0);
      final cols = await db.customSelect('PRAGMA table_info(project_info)').get();
      expect(cols.map((r) => r.read<String>('name')),
          contains('max_perception_radius'));
    });

    test('the new column is writable and keeps its CHECK', () async {
      final db = await v2();
      addTearDown(db.close);
      final dao = ProjectInfoDao(db);
      await dao.setMaxPerceptionRadius(25);
      expect((await dao.get())!.maxPerceptionRadius, 25);
      expect(() => dao.setMaxPerceptionRadius(-1), throwsArgumentError);
    });
  });

  group('Project settings dialog', () {
    late AppDatabase db;

    Future<void> openDialog(WidgetTester tester) async {
      tester.view.physicalSize = const Size(1920, 1200);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.reset);
      db = AppDatabase.memory();
      await tester.runAsync(() async {
        await ProjectInfoDao(db).init('P', '');
        await ProjectInfoDao(db).setMaxPerceptionRadius(12);
      });
      await tester.pumpWidget(ProviderScope(
        overrides: [
          projectInfoDaoProvider.overrideWithValue(ProjectInfoDao(db)),
          // Keep the overview cards off the database (drift streams leave
          // timers that the widget-test binding does not allow).
          nutrientsProvider.overrideWith((ref) => const Stream.empty()),
          substratesProvider.overrideWith((ref) => const Stream.empty()),
          lociProvider.overrideWith((ref) => const Stream.empty()),
          stagesProvider.overrideWith((ref) => const Stream.empty()),
          prototypesProvider.overrideWith((ref) => const Stream.empty()),
          environmentsProvider.overrideWith((ref) => const Stream.empty()),
        ],
        child: const MaterialApp(home: WorkspaceScreen()),
      ));
      await tester.tap(find.byTooltip('Project settings'));
      // The dialog reads project_info from the real (async) database.
      await tester.runAsync(
          () => Future<void>.delayed(const Duration(milliseconds: 100)));
      await tester.pumpAndSettle();
    }

    Future<void> closeAll(WidgetTester tester) async {
      await tester.pumpWidget(const SizedBox());
      await tester.runAsync(db.close);
    }

    Finder radiusField() => find.widgetWithText(TextField, '12');

    Future<int> savedRadius(WidgetTester tester) async =>
        (await tester.runAsync(() => ProjectInfoDao(db).get()))!
            .maxPerceptionRadius;

    testWidgets('shows the stored value and an empty seed', (tester) async {
      await openDialog(tester);
      expect(find.text('Project settings'), findsOneWidget);
      expect(radiusField(), findsOneWidget);
      final seed = find.widgetWithText(TextField, '');
      expect(seed, findsOneWidget);
      await closeAll(tester);
    });

    testWidgets('saves a valid value', (tester) async {
      await openDialog(tester);
      await tester.enterText(radiusField(), '30');
      await tester.tap(find.text('Save'));
      await tester.runAsync(
          () => Future<void>.delayed(const Duration(milliseconds: 100)));
      await tester.pumpAndSettle();
      expect(find.text('Project settings'), findsNothing);
      expect(await savedRadius(tester), 30);
      await closeAll(tester);
    });

    testWidgets('rejects negative and non-numeric values', (tester) async {
      await openDialog(tester);
      for (final bad in ['-3', 'abc', '']) {
        await tester.enterText(radiusField().evaluate().isEmpty
            ? find.byType(TextField).first
            : radiusField(), bad);
        await tester.tap(find.text('Save'));
        await tester.pump();
        expect(find.text('Enter a whole number >= 0'), findsOneWidget,
            reason: 'value "$bad"');
        expect(find.text('Project settings'), findsOneWidget);
      }
      expect(await savedRadius(tester), 12);
      await closeAll(tester);
    });

    testWidgets('Cancel does not save', (tester) async {
      await openDialog(tester);
      await tester.enterText(radiusField(), '99');
      await tester.tap(find.text('Cancel'));
      await tester.runAsync(
          () => Future<void>.delayed(const Duration(milliseconds: 100)));
      await tester.pumpAndSettle();
      expect(await savedRadius(tester), 12);
      await closeAll(tester);
    });
  });
}
