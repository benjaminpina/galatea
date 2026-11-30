program galateac_val;
{$mode objfpc}{$H+}
{ Arnés de validación del legacy. Usa las unidades de legacy_pascal/ sin
  modificarlas (solo se compilan con -Fu apuntando a esa carpeta) y escribe
  una fila CSV por ciclo con las mismas columnas que engine_go/cmd/validate:
  tick,eggs,immature,males,females,mean_r1,mean_r2
  Uso: galateac_val proyecto.pgl ciclos salida.csv }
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
    WriteLn('Uso: galateac_val proyecto.pgl ciclos salida.csv');
    Halt(1);
  end;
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
