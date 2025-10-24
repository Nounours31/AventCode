from __future__ import annotations 

import os
import sys

print(os.getcwd())
print(os.listdir())
print (f"Python Path : {os.getenv("PYTHONPATH")}")

#      module.fichier          classe 
# from tools.cParseFile import cParseFile

#      module.fichier           

import tools.cParseFile
from tools.cSort import cSort
from tools.cGraph import cGraph, cCell

import re
from typing import Self, reveal_type


class position:
    x: int
    y: int

    def __init__(self, x : int, y: int) :
        self.x = x
        self.y = y
    
    def __eq__ (self, p : position) -> bool:
        if ((p.x == self.x) and (p.y == self.y)):
            return True
        return False

    def __str__ (self) -> str:
        return f"[x:{self.x} / y:{self.y}]"
    
    def isInGrilles(self, gridX : int = 0, gridY : int = 0) -> bool :
        if self.x < gridX and self.x >= 0 and self.y < gridY and self.y >= 0:
            return True
        return False

    @staticmethod
    def ventres(p1: position, p2:position) -> list[position]:
        dx = p2.x - p1.x
        dy = p2.y - p1.y
        ventre1 = position(p1.x - dx, p1.y - dy)
        ventre2 = position(p2.x + dx, p2.y + dy)
        return [ventre1, ventre2]

    def ventresHarmonique(p1: position, p2:position, nb:int) -> list[position]:
        dx = p2.x - p1.x
        dy = p2.y - p1.y
        
        retour = []
        for i in range(1, nb +1, 1):
            ventre1 = position(p1.x - i * dx, p1.y - i * dy)
            ventre2 = position(p2.x + i * dx, p2.y + i * dy)
            retour.append(ventre1)
            retour.append(ventre2)

        return retour

class antennetype:
    t : str
    def __init__(self, t : str) :
        self.t = t
    
    def __eq__ (self, p : antennetype) -> bool:
        if ((p.t == self.t)):
            return True
        return False

    def __str__ (self) -> str:
        return f"[t:{self.t}]"


class antenne:
    p: position | None = None
    t: antennetype | None = None
    def __init__(self, t : antennetype, p: position) :
        self.t = t
        self.p = p

    @staticmethod
    def ventres(p1: antenne, p2:antenne, gridX:int, gridY:int) -> list[position]:
        [ventre1, ventre2] = position.ventres(p1.p, p2.p)
        retour : list[position] = []
        if ventre1.isInGrilles(gridX, gridY):
            retour.append(ventre1)
        if ventre2.isInGrilles(gridX, gridY):
            retour.append(ventre2)
        return retour

    @staticmethod
    def ventresHarmonique(p1: antenne, p2:antenne, gridX:int, gridY:int) -> list[position]:
        tab = position.ventresHarmonique(p1.p, p2.p, max(gridX, gridY))
        retour : list[position] = []
        for v in tab:
            if v.isInGrilles(gridX, gridY):
                retour.append(v)
        return retour

    @staticmethod
    def toStrings(a : dict[antennetype, list[antenne]]) -> str :
        retour : str = ""
        for k in a.keys():
            retour += f"{k}: \n"

            retour += "\t"
            for ant in a[k]:
                retour += f"{str(ant)}, "

            retour += "\n"
        return retour

    def __str__ (self) -> str:
        return f"[t:{str(self.t)} / p:{str(self.p)}]"
    
antennes : dict[antennetype, list[antenne]] = {}
ventresParType : dict[antennetype, list[position]] = {}
ventres : list[position] = []
grid_x : int = 0
grid_y : int = 0


def computeAllVentre (ants: dict[antennetype, list[antenne]], gridX:int, gridY:int) -> dict[antennetype, list[position]]:
    retour : dict[antennetype, list[position]] = {}
    for k in ants.keys():
        for i in range(0, len(ants[k]), 1):
            ant1 = ants[k][i]
            for j in range(i+1, len(ants[k]), 1):
                ant2 = ants[k][j]

                pos =  antenne.ventres(ant1, ant2, gridX, gridY)
                if len(pos) > 0:
                    if not k in retour.keys():
                        retour[k] = []
                    for p in pos:
                        if not p in retour[k]:
                            retour[k].append(p)    

    return retour

def computeAllVentreHarmonique (ants: dict[antennetype, list[antenne]], gridX:int, gridY:int) -> dict[antennetype, list[position]]:
    retour : dict[antennetype, list[position]] = {}
    for k in ants.keys():
        for i in range(0, len(ants[k]), 1):
            ant1 = ants[k][i]
            for j in range(i+1, len(ants[k]), 1):
                ant2 = ants[k][j]

                pos =  antenne.ventresHarmonique(ant1, ant2, gridX, gridY)
                if len(pos) > 0:
                    if not k in retour.keys():
                        retour[k] = []
                    for p in pos:
                        if not p in retour[k]:
                            retour[k].append(p)  

                    if not ant1.p in retour[k]:
                        retour[k].append(ant1.p)  

                    if not ant2.p in retour[k]:
                        retour[k].append(ant2.p)  


    return retour



def part1(data:str):
    parser = tools.cParseFile.cParseFile(data, vscode = "./2025/")
    if not parser.isFileValid():
        raise "Pas de fichier"

    total = 0
    position_x : int = 0
    position_y : int = -1
    with open(parser.getFile(), "rt", encoding="utf-8") as f :
        sline = f.readline()
        grid_x = len(sline) -1
        while sline:
            position_y += 1
            sline = sline.replace('\n', '').replace(' ', '')
            analyse = sline.replace('.','')
            if not len(analyse) == 0:
                position_x = -1
                for c in sline:
                    position_x += 1
                    if c == ".":
                        continue

                    if c == "#":
                        continue

                    if not c in antennes.keys():
                        antennes[c] = []
                    antennes[c].append(antenne(antennetype(c), position(position_x, position_y)))

            sline = f.readline()
        grid_y = position_y + 1 

            
    
    print (f"{antenne.toStrings(antennes)}") 

    ventresParType = computeAllVentre (antennes, grid_x, grid_y)
    for k in ventresParType.keys():
        for p in ventresParType[k]:
            if not p in ventres:
                ventres.append(p)


    nbVentre=0
    for k in ventresParType.keys():
        nbVentre += len(ventresParType[k])

    print(f"Ventre: {len(ventres):d}")
    retour : str = ""
    for k in ventresParType.keys():
        retour += f"{k}: \n"

        retour += "\t"
        for ant in ventresParType[k]:
            retour += f"{str(ant)}, "

        retour += "\n"
    print (retour)

    




    


def part2(data:str):
    parser = tools.cParseFile.cParseFile(data, vscode = "./2025/")
    if not parser.isFileValid():
        raise "Pas de fichier"

    position_x : int = 0
    position_y : int = -1
    with open(parser.getFile(), "rt", encoding="utf-8") as f :
        sline = f.readline()
        grid_x = len(sline) -1
        while sline:
            position_y += 1
            sline = sline.replace('\n', '').replace(' ', '')
            analyse = sline.replace('.','')
            if not len(analyse) == 0:
                position_x = -1
                for c in sline:
                    position_x += 1
                    if c == ".":
                        continue

                    if c == "#":
                        continue

                    if not c in antennes.keys():
                        antennes[c] = []
                    antennes[c].append(antenne(antennetype(c), position(position_x, position_y)))

            sline = f.readline()
        grid_y = position_y + 1 

            
    
    print (f"{antenne.toStrings(antennes)}") 

    ventresParType = computeAllVentreHarmonique (antennes, grid_x, grid_y)
    for k in ventresParType.keys():
        for p in ventresParType[k]:
            if not p in ventres:
                ventres.append(p)


    nbVentre=0
    for k in ventresParType.keys():
        nbVentre += len(ventresParType[k])

    print(f"Ventre: {len(ventres):d}")
    retour : str = ""
    for k in ventresParType.keys():
        retour += f"{k}: \n"

        retour += "\t"
        for ant in ventresParType[k]:
            retour += f"{str(ant)}, "

        retour += "\n"
    print (retour)


print(sys.getrecursionlimit())
sys.setrecursionlimit(15000)

part2("./data/jour8/data1.1")
