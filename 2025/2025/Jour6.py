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



class cPosition:
    ligne : int = 0
    colone : int = 0

    def __init__(self, i : int, j : int):
        self.ligne = i
        self.colone = j

    def getLine(self) -> int :
        return self.ligne

    def getColone(self) -> int :
        return self.colone

    def isAtPosition(self, i, j) -> bool :
        if (self.getLine() == i) and (self.getColone() == j) :
            return True
        return False

    def __str__(self) -> str :
        return f"(i:{self.ligne:3d} / j:{self.colone:3d})"
    

class cPositionOriente (cPosition):
    sens : cSens = None

    def __init__(self, i : int, j : int, s : cSens):
        super().__init__(i, j)
        self.sens = s

    def __str__(self) -> str :
        return f"[{super().__str__()} - {str(self.sens)}])"

    def getSens(self) -> cSens :
        return self.sens

    def getSensAsChr(self) -> chr :
        return str(self.sens)

    def isAtPositionMemeSens(self, i, j, s:cSens) -> bool :
        if (self.getLine() == i) and (self.getColone() == j) and (self.sens == s) :
            return True
        return False


class cSens:
    _HAUT = 0
    _DROITE = 1
    _BAS = 2
    _GAUCHE = 3
    iSens : int = _HAUT

    def __init__(self, i: int):
        self.iSens = i

    def __eq__(self, s:cSens):
        return self.iSens == s.iSens
    
    def __str__(self):
        if self.iSens == self._HAUT:
            return "^"
        if self.iSens == self._DROITE:
            return ">"
        if self.iSens == self._GAUCHE:
            return "<"
        if self.iSens == self._BAS:
            return "v"

    def rotate90(self):
        self.iSens += 1
        if self.iSens > self._GAUCHE:
            self.iSens = self._HAUT
    
    @staticmethod
    def fromChr(c: chr) -> cSens:
        if c == "^":
            return cSens(cSens._HAUT)
        if c == ">":
            return cSens(cSens._DROITE)
        if c == "<":
            return cSens(cSens._GAUCHE)
        if c == "v":
            return cSens(cSens._BAS)

    @staticmethod
    def fromCsens(s: cSens) -> cSens:
        return cSens(s.iSens)

    def isHaut(self) -> bool:
        return self.iSens == self._HAUT
    def isBas(self) -> bool:
        return self.iSens == self._BAS 
    def isGauche(self) -> bool:
        return self.iSens == self._GAUCHE 
    def isDroit(self) -> bool:
        return self.iSens == self._DROITE 





class cTrajet:
    depart : cPosition | None  = None
    lastSens : cSens = None
    lastPosition : cPosition | None  = None
    chemin : list[cPosition] = []


    def __init__(self):
        None
    
    def __str__(self):
        retour = ""
        retour += f"depart: {str(self.depart)}\nChemin: \n"
        i = 0
        for c in self.chemin:
            i += 1
            retour += f"\t {i:3d} - {str(c)}\n"
        return retour

    def cheminPassePar(self, i: int, j : int)  :
        for o in self.chemin:
            if o.isAtPosition (i,j) :
                return True
        return False

    def addEtape(self, i: int, j : int)  :
        if not self.cheminPassePar (i, j): 
            self.chemin.append(cPosition(i,j))
        self.lastPosition = cPosition(i,j)

    def chemine(self, m: cMap)  :
        ligne = self.lastPosition.getLine()
        colone = self.lastPosition.getColone()

        
        cheminTrouve = False
        while not cheminTrouve: 
            offset_i = 0
            offset_j = 0

            if self.lastSens.isHaut():
                offset_i = -1
            if self.lastSens.isDroit():
                offset_j = +1
            if self.lastSens.isGauche():
                offset_j = -1
            if self.lastSens.isBas():
                offset_i = +1
            
            newPos_Ligne = ligne + offset_i
            newPos_Colone = colone + offset_j

            if newPos_Ligne < 0:
                return
            elif newPos_Ligne >= m.size.getLine():
                return
            
            elif newPos_Colone < 0:
                return
            elif newPos_Colone >= m.size.getColone():
                return
            
            elif not m.isObstacle(newPos_Ligne, newPos_Colone):
                cheminTrouve = True
                self.addEtape(newPos_Ligne, newPos_Colone)
                self.chemine(m)
            
            else:
                cheminTrouve = False
                self.lastSens.rotate90()
            


    def setDepart(self, i: int, j : int, sens: chr) :
        self.depart = cPosition(i,j)
        self.lastPosition = cPosition(i,j)
        self.chemin = [self.lastPosition]
        self.lastSens= cSens.fromChr(sens)
        return self.depart

    def isCurrentPosition(self, i, j):
        return  self.depart.isAtPosition(i,j)
    
    def toStringPosition(self):
        if self.lastSens.isHaut():
            return "^"
        if self.lastSens.isDroit():
            return ">"
        if self.lastSens.isGauche():
            return "<"
        if self.lastSens.isBas():
            return "v"

LOOP = 1
NOLOOP = 0

class cTrajetOriente:
    depart : cPositionOriente | None  = None
    lastPosition : cPositionOriente | None  = None
    chemin : list[cPositionOriente] = []


    def __init__(self):
        None
    
    def __str__(self):
        retour = ""
        retour += f"depart: {str(self.depart)}\nChemin: \n"
        i = 0
        for c in self.chemin:
            i += 1
            retour += f"\t {i:3d} - {str(c)}\n"
        return retour


    def cheminPassePar(self, i: int, j : int)  :
        for o in self.chemin:
            if o.isAtPosition (i,j) :
                return True
        return False

    def jeSuisDejaPasseParIciDansCeSens(self, i: int, j : int, c:cSens) -> bool :
        for o in self.chemin:
            if o.isAtPositionMemeSens (i,j, c) :
                return True
        return False

    def addEtape(self, i: int, j : int, s : cSens)  :
        if not self.cheminPassePar (i, j): 
            self.chemin.append(cPositionOriente(i,j,s))
        self.lastPosition = cPositionOriente(i,j,s)

    def chemine(self, m: cMap) -> int :
        ligne = self.lastPosition.getLine()
        colone = self.lastPosition.getColone()
        sens = cSens.fromCsens(self.lastPosition.getSens())
        
        cheminTrouve = False
        while not cheminTrouve: 
            offset_i = 0
            offset_j = 0

            if sens.isHaut():
                offset_i = -1
            if sens.isDroit():
                offset_j = +1
            if sens.isGauche():
                offset_j = -1
            if sens.isBas():
                offset_i = +1
            
            newPos_Ligne = ligne + offset_i
            newPos_Colone = colone + offset_j

            if newPos_Ligne < 0:
                return NOLOOP
            elif newPos_Ligne >= m.size.getLine():
                return NOLOOP
            
            elif newPos_Colone < 0:
                return NOLOOP
            elif newPos_Colone >= m.size.getColone():
                return NOLOOP
            
            elif not m.isObstacle(newPos_Ligne, newPos_Colone):
                cheminTrouve = True
                if self.jeSuisDejaPasseParIciDansCeSens (newPos_Ligne, newPos_Colone, sens):
                    return LOOP 
                
                self.addEtape(newPos_Ligne, newPos_Colone, sens)
                if self.chemine(m) == LOOP:
                    return LOOP
            
            else:
                cheminTrouve = False
                sens.rotate90()
        return NOLOOP
            


    def getDepart(self) :
        return self.depart

    def setDepart(self, i: int, j : int, iSens: chr) :
        sens : cSens = cSens.fromChr(iSens)
        self.depart = cPositionOriente(i,j, sens)
        self.lastPosition = cPositionOriente(i,j, sens)
        self.chemin = [self.lastPosition]


    def isCurrentPosition(self, i, j):
        return  self.depart.isAtPosition(i,j)
    
    def toStringPosition(self):
        return str(self.lastSens)

class cMap:
    obstacle : list[cPosition] = []
    size : cPosition | None  = None
    
    
    def __init__(self):
        self.obstacle = []
        self.depart = cPosition(0,0)
        self.size = cPosition(0,0)
    
    def setSize(self, i: int, j : int) :
        self.size = cPosition(i,j)


    def addObstacle(self, i: int, j : int)  :
        self.obstacle.append(cPosition(i,j))

    def rmObstacle(self, i: int, j : int)  :
        for o in self.obstacle:
            if o.isAtPosition (i,j) :
                self.obstacle.remove(o)

    def isObstacle(self, i: int, j : int) -> bool :
        for o in self.obstacle:
            if o.isAtPosition (i,j) :
                return True
        return False
        
    def __str__(self):
        retour : str = ""
        for i  in range(0, self.size.getLine(), 1):
            for j  in range(0, self.size.getColone(), 1):
                if self.isObstacle(i, j):
                    retour += "#"
                else:
                    retour += "."
            retour += "\n"
        retour += "\n"
        return retour

    def toString(self, t : cTrajet):
        retour : str = ""
        for i  in range(0, self.size.getLine(), 1):
            for j  in range(0, self.size.getColone(), 1):
                if self.isObstacle(i, j):
                    retour += "#"
                #elif t.isCurrentPosition(i, j):
                #    retour += t.toStringPosition()
                elif t.cheminPassePar(i, j):
                    retour += "X"
                else:
                    retour += '.'
                    
            retour += "\n"
        retour += "\n"
        return retour




def part1(data:str):
    parser = tools.cParseFile.cParseFile(data, vscode = "./2025/")
    if not parser.isFileValid():
        raise "Pas de fichier"

    m : cMap = cMap()
    t : cTrajet = cTrajet()
    with open(parser.getFile(), "rt", encoding="utf-8") as f :
        i = -1
        maxJ = 0
        sline = f.readline()
        while sline:
            i +=  1
            j = -1
            maxJ = len(sline) - 1
            for c in sline:
                j += 1
                if c == "#":
                    m.addObstacle (i=i, j=j)
                if c == "^" or c == ">" or c == "v" or c == "<" :
                    t.setDepart (i=i, j=j, sens = c)

            sline = f.readline()
        m.setSize (i + 1, maxJ +1)
    
    print (f"map : \n{m.toString(t)}")
    t.chemine(m)
    print (f"map : \n{m.toString(t)}")
    print (f"chemin : {len(t.chemin)}")
    print (f"chemin : {str(t)}")




    


def part2(data:str):
    parser = tools.cParseFile.cParseFile(data, vscode = "./2025/")
    if not parser.isFileValid():
        raise "Pas de fichier"

    m : cMap = cMap()
    t : cTrajetOriente = cTrajetOriente()
    with open(parser.getFile(), "rt", encoding="utf-8") as f :
        i = -1
        maxJ = 0
        sline = f.readline()
        while sline:
            i +=  1
            j = -1
            maxJ = len(sline) - 1
            for c in sline:
                j += 1
                if c == "#":
                    m.addObstacle (i=i, j=j)
                if c == "^" or c == ">" or c == "v" or c == "<" :
                    t.setDepart (i=i, j=j, iSens = c)

            sline = f.readline()
        m.setSize (i + 1, maxJ +1)
    
    print (f"map : \n{m.toString(t)}")
    rc = t.chemine(m)
    print (f"map : \n{m.toString(t)}")
    print (f"chemin : {len(t.chemin)}")
    print (f"chemin : {str(t)}")
    if rc == LOOP:
        print (f"chemin : LOOP")
    
    nbloop = 0
    nb = 0
    for newObstacle in t.chemin:
        nb += 1
        m.addObstacle (i=newObstacle.getLine(), j=newObstacle.getColone())
        t2 : cTrajetOriente = cTrajetOriente()
        x = t.getDepart()
        t2.setDepart(x.getLine(), x.getColone(), x.getSensAsChr())
        rc = t2.chemine(m)
        if rc == LOOP:
            nbloop += 1
            print (f"chemin : LOOP - nb {nbloop:3d}")
        else:
            print (f"chemin : {nb:3d}")


        m.rmObstacle (i=newObstacle.getLine(), j=newObstacle.getColone())

print(sys.getrecursionlimit())
sys.setrecursionlimit(15000)

part2("./data/jour6/data1.1")
