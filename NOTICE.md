# What each licence covers

InkEpoch's own code is © Oliver Ernster, under the GNU General Public License,
version 3: see [LICENSE](LICENSE). The maps, figures, roads, words and pictures
built into it are separate works by other people. They keep their own terms; the GPL does not replace them.

## Borders

`internal/infrastructure/borders/borders.bin` holds the borders of
[Cliopatria](https://github.com/Seshat-Global-History-Databank/cliopatria) 0.2.2,
part of the Seshat Global History Databank, under
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

- **By:** James S. Bennett, Erin Mutch, Andrew Tollefson, Ed Chalstrey, Majid
  Benam, Enrico Cioni, Jenny Reddish, Jakob Zsambok, Jill Levine, C. Justin Cook,
  Pieter Francois, Daniel Hoyer and Peter Turchin.
- **Described in:** "Cliopatria: a geospatial database of world-wide political
  entities from 3400BCE to 2024CE", Scientific Data, 2025,
  <https://doi.org/10.1038/s41597-025-04516-9>.
- **Changed here:** every corner is put on a grid of 0.02 degrees and records that
  only group others are left out.

You may use the borders under CC BY 4.0 alone, without the GPL. They come with no
warranty; their authors do not endorse InkEpoch.

## Coasts

The same file holds the land and lakes of [Natural Earth](https://www.naturalearthdata.com),
which are in the public domain.

## Figures of the cities

`internal/infrastructure/packed/data/cities.bin` holds how many people cities had,
by three tellers.

- **Tertius Chandler and George Modelski**, as put in tables and on the map by
  Meredith Reba, Femke Reitsma and Karen C. Seto in "Spatializing 6,000 years of
  global urbanization from 3700 BC to AD 2000", Scientific Data 3, 2016. The
  record each file has at DataCite states
  [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/):
  [Chandler](https://doi.org/10.6084/m9.figshare.2059494)
  ([record](https://api.datacite.org/dois/10.6084/m9.figshare.2059494)),
  [Modelski, ancient](https://doi.org/10.6084/m9.figshare.2059497)
  ([record](https://api.datacite.org/dois/10.6084/m9.figshare.2059497)) and
  [Modelski, modern](https://doi.org/10.6084/m9.figshare.2059500)
  ([record](https://api.datacite.org/dois/10.6084/m9.figshare.2059500)).
- **E. Buringh**, "European urban population, 700 to 2000", version 1.1, DANS,
  <https://doi.org/10.17026/dans-xzy-u62q>, under
  [CC0](https://creativecommons.org/publicdomain/zero/1.0/).
- **Changed here:** rows for one city are joined under the name and the place its
  Wikipedia article gives. Figures under 1,000 are left out, as are those Buringh
  worked out from others and those that differ from the ones on both sides of them
  by a slip of typing. So are four that were read by hand and cannot be right. No figure is added or altered.

## Roads

`internal/infrastructure/packed/data/roads.bin` holds three sets, each under
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/):

- **Roman Empire:** "A High-Resolution Dataset of Roads of the Roman Empire:
  Itiner-e static version 2024", by Pau de Soto, Adam Pažout, Tom Brughmans and
  others, <https://doi.org/10.5281/zenodo.17122148>.
- **Islamic world:** al-Thurayyā, <https://althurayya.github.io>, by Masoumeh
  Seydi and Maxim Romanov, after Georgette Cornu's atlas (Brill, 1983).
- **Northern Europe:** "Viabundus map of premodern European transport and
  mobility", version 2.1, by Bart Holterman, Maria Carina Dengg and others,
  <https://doi.org/10.5281/zenodo.25012263>.
- **Changed here:** the lines are simplified, every corner put on a grid of 0.02
  degrees. Roman sea lanes that run together are drawn once.

## Words, places and old maps

The sentences on the voyages and the old maps are Wikipedia's, under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/). Those
of the guide to the ports are from W. H. Schoff's translation of the Periplus, in
the public domain. Each old map's picture has its own licence.
[SOURCES.md](SOURCES.md) names the maker, the page and the licence of every one.

## Articles

Those a reader opens are Wikipedia's too, under the same licence; each picture has
its own, shown beside it.

## Libraries and fonts

`golang.org/x` libraries are under the BSD 3-Clause licence. The DejaVu fonts are
under [their own](https://github.com/oernster/reMarkablePro-common/blob/main/ui/canvas/fonts/LICENSE-DejaVu.txt),
kept beside them in reMarkablePro-common. A built copy given to anybody else must
have both licences with it.

## Additional permission

Under section 7 of the GNU General Public License, version 3, I give this
additional permission for my own code here and in reMarkablePro-common:

> You may combine this program with the material listed above and convey the
> result, with that material under its own licence rather than under the GPL.
> The GPL still governs the program's own code.

You may leave this permission out of your own copy, as that section says.
