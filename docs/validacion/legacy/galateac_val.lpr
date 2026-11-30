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
  Classes, SysUtils, Comunes, Proyectos, Agentes, Entornos, Elementos;
type
  TArnes = class
  public
    Proyecto: TProyecto;
    Ciclos: Integer;
    Salida: TextFile;
    procedure Ciclo(Sender: TObject; Ciclo: Integer; Info: TStringList);
  end;
procedure TArnes.Ciclo(Sender: TObject; Ciclo: Integer; Info: TStringList);
var
  i, Inm, Mac, Hem: Integer;
  SumaAgua, SumaAzucar: Double;
  n: Integer;
  Agente: TAgente;
  Fmt: TFormatSettings;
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
  if n = 0 then
  begin
    SumaAgua := 0;
    SumaAzucar := 0;
    n := 1;
  end;
  WriteLn(Salida, Ciclo, ',', Proyecto.Entorno.ListaHuevos.Contador, ',', Inm,
      ',', Mac, ',', Hem, ',', FormatFloat('0.0000', SumaAgua / n, Fmt), ',',
      FormatFloat('0.0000', SumaAzucar / n, Fmt));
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
  WriteLn(Arnes.Salida, 'tick,eggs,immature,males,females,mean_r1,mean_r2');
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
