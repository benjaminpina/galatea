program galateac_val;
{$mode objfpc}{$H+}
{ Arnés de validación del legacy. Usa las unidades de legacy_pascal/ sin
  modificarlas (se compilan con -Fu apuntando a esa carpeta), salvo
  Proyectos.pas, que se toma de la copia de esta carpeta (-Fulegacy primero;
  ver la guarda en TProyecto.Copula). Escribe una fila CSV por ciclo con las
  mismas columnas que engine_go/cmd/validate:
  tick,eggs,immature,males,females,mean_r1,mean_r2
  Uso: galateac_val proyecto.pgl ciclos salida.csv [semilla] }
uses
  {$IFDEF UNIX}{$IFDEF UseCThreads}
  cthreads,
  {$ENDIF}{$ENDIF}
  Classes, SysUtils, Math, Comunes, Proyectos, Agentes, Entornos, Elementos,
  ValContadores;
const
  Cabecera = 'tick,eggs,immature,males,females,mean_r1,mean_r2,'
    + 'dec_move,dec_rest,dec_feed,dec_fight_display,dec_fight_escalate,'
    + 'dec_fight_retreat,dec_court_display,dec_court_escalate,dec_court_accept,'
    + 'dec_court_reject,dec_oviposit,dec_die,combats_started,courtships_started,'
    + 'combat_wins,copulations,packets,fertilized,laid,hatched,'
    + 'deaths_starvation,deaths_age,deaths_decision,deaths_egg,'
    + 'occ_cells,dist_src,allele_mean,allele_dom';
var
  Celdas: array of Boolean; { reutilizado: X * 1000 + Y }
type
  TArnes = class
  public
    Proyecto: TProyecto;
    Ciclos: Integer;
    Salida: TextFile;
    Previo: array[0..vcNumContadores - 1] of Int64;
    procedure Ciclo(Sender: TObject; Ciclo: Integer; Info: TStringList);
  end;
procedure TArnes.Ciclo(Sender: TObject; Ciclo: Integer; Info: TStringList);
var
  i, Inm, Mac, Hem: Integer;
  SumaAgua, SumaAzucar: Double;
  n: Integer;
  Agente: TAgente;
  Fmt: TFormatSettings;
  NCeldas, k, p: Integer;
  Fuentes: array of TDinamico;
  d, dmin, SumaDist, SumaAlelo, NDom: Double;
  NAlelos: Integer;
  Linea: string;
begin
  Fmt := DefaultFormatSettings;
  Fmt.DecimalSeparator := '.';
  Inm := 0; Mac := 0; Hem := 0;
  SumaAgua := 0; SumaAzucar := 0;
  { Corrección del arnés para un fallo del legacy (no se modifica legacy_pascal/).
    Si el compañero de un combate o cortejo muere, el sobreviviente conserva en
    Interactuante un puntero a un objeto ya liberado, y ProveeValoresReferencia
    lo desreferencia (Interactuante as TAgente) y falla con EAccessViolation.
    El legacy ya tiene la salida correcta: DinamicaCortejo y DinamicaCombate
    detectan que el compañero no está en la lista y rechazan o dan la victoria,
    pero ese código se alcanza después del acceso fallido. Aquí se pone
    Interactuante en nil (solo se compara el puntero con la lista, sin
    desreferenciarlo) y las dos rutinas hacen el resto como siempre. }
  with Proyecto.Entorno.ListaAgentes do
    for i := 1 to Contador do
    begin
      Agente := Elementos[i];
      if (Agente.Situacion in [stCombate, stCortejo]) and
          Assigned(Agente.Interactuante) and
          (IndiceDe(TAgente(Agente.Interactuante)) = 0) then
        Agente.Interactuante := nil;
    end;
  with Proyecto.Entorno.ListaAgentes do
  begin
    n := Contador;
    for i := 1 to Contador do
    begin
      Agente := Elementos[i];
      if not Agente.Adulto then
        Inc(Inm)
      else if Agente.Sexo = sxMacho then
        Inc(Mac)
      else
        Inc(Hem);
      SumaAgua := SumaAgua + Agente.Reservas.Agua;
      SumaAzucar := SumaAzucar + Agente.Reservas.Azucar;
    end;
  end;
  { Ocupación espacial, distancia media a la fuente más cercana y alelos del
    primer locus continuo (media del valor y fracción de alelos dominantes). }
  if Length(Celdas) = 0 then
    SetLength(Celdas, 1000 * 1000);
  NCeldas := 0;
  SumaDist := 0; SumaAlelo := 0; NDom := 0; NAlelos := 0;
  SetLength(Fuentes, 0);
  with Proyecto.Entorno.ListaDinamicos do
    for i := 1 to Contador do
      if Elementos[i].TipoED <> edStOvpscn then
      begin
        SetLength(Fuentes, Length(Fuentes) + 1);
        Fuentes[High(Fuentes)] := Elementos[i];
      end;
  with Proyecto.Entorno.ListaAgentes do
    for i := 1 to Contador do
    begin
      Agente := Elementos[i];
      k := Agente.X * 1000 + Agente.Y;
      if not Celdas[k] then
      begin
        Celdas[k] := True;
        Inc(NCeldas);
      end;
      dmin := 1E9;
      for p := 0 to High(Fuentes) do
      begin
        d := Sqrt(Sqr(Agente.X - Fuentes[p].X) + Sqr(Agente.Y - Fuentes[p].Y));
        if d < dmin then dmin := d;
      end;
      if Length(Fuentes) > 0 then SumaDist := SumaDist + dmin;
      SumaAlelo := SumaAlelo + Agente.Genotipo.PatContinuos[1].Valor
          + Agente.Genotipo.MatContinuos[1].Valor;
      if Agente.Genotipo.PatContinuos[1].Cualidad = cdDominante then
        NDom := NDom + 1;
      if Agente.Genotipo.MatContinuos[1].Cualidad = cdDominante then
        NDom := NDom + 1;
      Inc(NAlelos, 2);
    end;
  if n = 0 then
  begin
    SumaAgua := 0;
    SumaAzucar := 0;
    n := 1;
  end;
  Linea := IntToStr(Ciclo) + ',' + IntToStr(Proyecto.Entorno.ListaHuevos.Contador)
      + ',' + IntToStr(Inm) + ',' + IntToStr(Mac) + ',' + IntToStr(Hem) + ','
      + FormatFloat('0.0000', SumaAgua / n, Fmt) + ','
      + FormatFloat('0.0000', SumaAzucar / n, Fmt);
  for k := 0 to vcNumContadores - 1 do
  begin
    Linea := Linea + ',' + IntToStr(ValC[k] - Previo[k]);
    Previo[k] := ValC[k];
  end;
  with Proyecto.Entorno.ListaAgentes do
    for i := 1 to Contador do
      Celdas[Elementos[i].X * 1000 + Elementos[i].Y] := False;
  Linea := Linea + ',' + IntToStr(NCeldas);
  if n > 0 then
    Linea := Linea + ',' + FormatFloat('0.0000', SumaDist / n, Fmt)
  else
    Linea := Linea + ',0.0000';
  if NAlelos > 0 then
    Linea := Linea + ',' + FormatFloat('0.0000', SumaAlelo / NAlelos, Fmt)
        + ',' + FormatFloat('0.0000', NDom / NAlelos, Fmt)
  else
    Linea := Linea + ',0.0000,0.0000';
  WriteLn(Salida, Linea);
  if (Ciclo >= Ciclos) or
      ((Proyecto.Entorno.ListaAgentes.Contador = 0)
        and (Proyecto.Entorno.ListaHuevos.Contador = 0)) then
    Proyecto.Detener;
end;
var
  Arnes: TArnes;
begin
  if ParamCount < 3 then
  begin
    WriteLn('Uso: galateac_val proyecto.pgl ciclos salida.csv [semilla]');
    Halt(1);
  end;
  { Randomize siembra con el reloj en segundos: las corridas lanzadas en
    paralelo en el mismo segundo salían idénticas. Con un cuarto argumento
    cada repetición recibe su propia semilla. }
  if ParamCount >= 4 then
    RandSeed := StrToInt(ParamStr(4))
  else
    Randomize;
  Arnes := TArnes.Create;
  Arnes.Ciclos := StrToInt(ParamStr(2));
  AssignFile(Arnes.Salida, ParamStr(3));
  Rewrite(Arnes.Salida);
  WriteLn(Arnes.Salida, Cabecera);
  FillChar(ValC, SizeOf(ValC), 0);
  FillChar(Arnes.Previo, SizeOf(Arnes.Previo), 0);
  Arnes.Proyecto := TProyecto.Create;
  Arnes.Proyecto.Carga(ParamStr(1));
  if not FileExists(Arnes.Proyecto.ArchivoEntorno) then
  begin
    WriteLn('Falta el archivo de entorno: ', Arnes.Proyecto.ArchivoEntorno);
    Halt(1);
  end;
  Arnes.Proyecto.Entorno.Carga(Arnes.Proyecto.ArchivoEntorno);
  Arnes.Proyecto.OnCiclo := @Arnes.Ciclo;
  Arnes.Proyecto.Visualizar := False;
  Arnes.Proyecto.Ejecutar;
  CloseFile(Arnes.Salida);
end.
