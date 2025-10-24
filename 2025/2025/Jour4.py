import os
print(os.getcwd())
print(os.listdir())
print (f"Python Path : {os.getenv("PYTHONPATH")}")
#      module.fichier          classe 
# from tools.cParseFile import cParseFile

#      module.fichier           
import tools.cParseFile
from tools.cSort import cSort

import cInputParser
import re

ToFind = ['X','M','A','S']
ToFindCroix = ['M','A','S']

def parcour (m:list[list[chr]], i, j, nbligne, nbcolone, sensI, sensJ) -> int:
    nbCharToMatch = len(ToFind)
    if (((i + sensI * (nbCharToMatch -1)) >= nbligne) or ((i + sensI * (nbCharToMatch -1)) < 0)):
        return 0
    if (((j + sensJ * (nbCharToMatch -1)) >= nbcolone) or ((j + sensJ * (nbCharToMatch -1)) < 0)):
        return 0
    
    isFind = True
    for k in range (0, nbCharToMatch, 1):
        if not (m[i + sensI * k][j + sensJ * k] == ToFind[k]):
            isFind = False
            break
    if isFind:
        return 1
    return 0

def action (m:list[list[chr]]) -> int:
    nbligne : int = len(m)
    nbcolone : int = len(m[0])

    nbsol = 0
    for i in range(0, nbligne, 1):
        for j in range(0, nbcolone, 1):
            nbsol += parcour (m, i, j, nbligne, nbcolone, +1, +0)
            nbsol += parcour (m, i, j, nbligne, nbcolone, +1, +1)
            nbsol += parcour (m, i, j, nbligne, nbcolone, +0, +1)
            nbsol += parcour (m, i, j, nbligne, nbcolone, -1, +1)
            nbsol += parcour (m, i, j, nbligne, nbcolone, -1, +0)
            nbsol += parcour (m, i, j, nbligne, nbcolone, -1, -1)
            nbsol += parcour (m, i, j, nbligne, nbcolone, +0, -1)
            nbsol += parcour (m, i, j, nbligne, nbcolone, +1, -1)
    return nbsol

def part1(data:str):
    parser = tools.cParseFile.cParseFile(data, vscode = "./2025/")
    if not parser.isFileValid():
        raise "Pas de fichier"

    matrice : list[list[chr]] = []
    i : int = 0
    with open(parser.getFile(), "rt", encoding="utf-8") as f :
        sline = f.readline()
        while sline:
            sline = sline.removesuffix("\n")
            matrice.append([])
            for c in sline:
                matrice[i].append (c)
            i += 1
            sline = f.readline()
    x = action (matrice)
    print (f"Nb XMAS: {x}")



def parcourCroix (m:list[list[chr]], i, j, nbligne, nbcolone) -> int:
    nbCharToMatch = len(ToFindCroix)
    if nbCharToMatch != 3:
        return 0
    
    tailleCroixEnCellule=1
    
    if (((i + tailleCroixEnCellule) >= nbligne) or ((i - tailleCroixEnCellule) < 0)):
        return 0

    if (((j + tailleCroixEnCellule) >= nbcolone) or ((j - tailleCroixEnCellule) < 0)):
        return 0

    # ok dans la premiere diagonale
    print (f"i:{i} j:{j} == m[i-1][j-1]: {m[i-1][j-1]} m[i][j]:{m[i][j]} m[i+1][j+1]:{m[i+1][j+1]} - m[i+1][j-1]:{m[i+1][j-1]} m[i][j]:{m[i][j]} m[i-1][j+1]:{m[i-1][j+1]}")
    isOK = True

    isDiagOK =  ((m[i-1][j-1] == ToFindCroix[0]) and (m[i][j] == ToFindCroix[1]) and (m[i+1][j+1] == ToFindCroix[2]))
    isDiagOK =  isDiagOK or ((m[i-1][j-1] == ToFindCroix[2]) and (m[i][j] == ToFindCroix[1]) and (m[i+1][j+1] == ToFindCroix[0]))
    isOK = isOK and isDiagOK

    # ok dans la seconde diagonale
    isDiagOK = ((m[i+1][j-1] == ToFindCroix[0]) and (m[i][j] == ToFindCroix[1]) and (m[i-1][j+1] == ToFindCroix[2]))
    isDiagOK = isDiagOK or ((m[i+1][j-1] == ToFindCroix[2]) and (m[i][j] == ToFindCroix[1]) and (m[i-1][j+1] == ToFindCroix[0]))
    isOK = isOK and isDiagOK

    if isOK:
        return 1
    return 0

def action2 (m:list[list[chr]]) -> int:
    nbligne : int = len(m)
    nbcolone : int = len(m[0])

    nbsol = 0
    for i in range(0, nbligne, 1):
        for j in range(0, nbcolone, 1):
            nbsol += parcourCroix (m, i, j, nbligne, nbcolone)
    return nbsol

def part2(data:str):
    parser = tools.cParseFile.cParseFile(data, vscode = "./2025/")
    if not parser.isFileValid():
        raise "Pas de fichier"

    matrice : list[list[chr]] = []
    i : int = 0
    with open(parser.getFile(), "rt", encoding="utf-8") as f :
        sline = f.readline()
        while sline:
            sline = sline.removesuffix("\n")
            matrice.append([])
            for c in sline:
                matrice[i].append (c)
            i += 1
            sline = f.readline()
    x = action2 (matrice)
    print (f"Nb XMAS: {x}")
            

part2("./data/jour4/data1.2")