# El misteri de l'assassinat SQL

![Il·lustració d'un detectiu que mira un tauler d'indicis](174092-clue-illustration.png)

Hi ha hagut un assassinat a Tarragona! El misteri de l'assassinat SQL està dissenyat per ser alhora una lliçó autoguiada per aprendre conceptes i ordres d'SQL i un joc divertit per a usuaris experimentats d'SQL que vulguin resoldre un crim intrigant.

Si només vols resoldre el misteri, ves a [mystery.knightlab.com](https://mystery.knightlab.com). Si ets nou en SQL, potser vols començar pel [nostre recorregut guiat](https://mystery.knightlab.com/walkthrough.html). No t'ensenyarà tot el que hi ha sobre SQL, però hauria d'ensenyar-te tot el que necessites per resoldre el misteri.

## Què més hi ha aquí?

Abans de construir la versió web, vam dissenyar això perquè la gent ho descarregués i resolgués el misteri al seu ordinador. Si t'interessa, continua llegint.

## Què necessites per resoldre-ho al teu ordinador

* **sql-murder-mystery.db**: Aquest fitxer de base de dades SQLite conté totes les dades amb què treballaràs.
* **prompt**: Segons el teu nivell d'experiència amb SQL, trobaràs l'enunciat a [prompt_experienced](https://github.com/NUKnightLab/sql-mysteries/blob/master/prompt_experienced.pdf) o a [prompt_beginner](https://github.com/NUKnightLab/sql-mysteries/blob/master/prompt_beginner.pdf).
* **[reference](https://github.com/NUKnightLab/sql-mysteries/blob/master/reference.pdf)**: Un curs intensiu sobre conceptes i ordres d'SQL.
* **un entorn SQLite al teu gust**: Per a principiants, recomanem fer servir [SQLiteStudio](https://sqlitestudio.pl/), que és una bona interfície gràfica per inspeccionar les dades i escriure consultes.

## Per començar
* **Per a principiants d'SQL**: comença pel reference, llegeix el fitxer [prompt_beginner](https://github.com/NUKnightLab/sql-mysteries/blob/master/prompt_beginner.pdf) i posa't en marxa [instal·lant SQLiteStudio i carregant el fitxer de la base de dades](https://github.com/NUKnightLab/sql-mysteries/blob/master/sqlite_studio.pdf). Si et quedes encallat en algun moment, pots tornar al reference quan vulguis, o obrir una [incidència a GitHub](https://github.com/NUKnightLab/sql-mysteries/issues) perquè puguem millorar les instruccions.

* **Per a usuaris experimentats d'SQL**: llegeix el fitxer [prompt_experienced](https://github.com/NUKnightLab/sql-mysteries/blob/master/prompt_experienced.pdf), després descarrega el fitxer sql-murder-mystery.db i fes servir l'entorn SQL que prefereixis per resoldre el misteri. Pots fer servir el reference per refrescar la memòria sobre SQL. Intenta completar l'activitat del tot dins del teu entorn SQL (sense prendre notes)!


## Comprovar la solució
Escriu les consultes següents al teu entorn SQL per comprovar si has trobat l'assassí correcte:

```SQL
INSERT INTO solution VALUES (1, "Insereix aquí el nom de la persona que has trobat");

SELECT value FROM solution;
```


## Docker

La branca `cat` publica automàticament una imatge a GitHub Container Registry amb la GitHub Action `.github/workflows/docker-publish.yml`:

```bash
docker run --rm -p 8080:8080 ghcr.io/krosk93/sql-mysteries:latest
```

Obre [http://localhost:8080](http://localhost:8080) al navegador.

Per construir-la i executar-la localment:

```bash
docker build -t sql-mysteries .
docker run --rm -p 8080:8080 sql-mysteries
```

La imatge parteix de `scratch`, inclou un servidor HTTP estàtic en Go (concurrent, `keep-alive`, gzip i cache), els assets precomprimits i només els fitxers necessaris per al joc, i s'executa amb l'usuari `nobody` al port `8080`.

## Autors

* [Joon Park](https://twitter.com/JoonParkMusic)
* [Cathy He](https://twitter.com/Cathy_MeiyingHe)

## Inspiració
Aquest misteri d'assassinat es va inspirar en [un crim a la veïna Terminal City](https://github.com/veltman/clmystery "misteri d'assassinat de línia d'ordres").

## Copyright i llicència
El codi original d'aquest projecte es publica sota [la llicència MIT](https://github.com/NUKnightLab/sql-mysteries/blob/master/LICENSE).

El text original i la resta de contingut d'aquest projecte es publiquen sota [Creative Commons CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).

Els components web personalitzats de consultes SQL utilitzats aquí estan adaptats a partir de codi creat i alliberat al domini públic per Zi Chong Kao, creador de [Select Star SQL](https://selectstarsql.com/).

[Imatge del detectiu de rambleron](https://www.vecteezy.com/vector-art/174092-clue-illustration) utilitzada sota la llicència gratuïta de Vecteezy.
