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





def compute (resultat : int, valeurcourante : int, operandes: list[str]) -> int :
    if len(operandes) == 1:
        if valeurcourante * int(operandes[0]) == resultat:
            return resultat

        elif valeurcourante + int(operandes[0]) == resultat:
            return resultat
        
        else:
            return 0

    else:
        suboperandes = operandes[1 : len(operandes)]
        valintermediaire = (valeurcourante if (valeurcourante >= 0) else 1) * int(operandes[0])
        if (resultat == compute (resultat, valintermediaire, suboperandes)):
            return resultat

        valintermediaire = (valeurcourante if (valeurcourante >= 0) else 0)  + int(operandes[0])
        if (resultat == compute (resultat, valintermediaire, suboperandes)):
            return resultat

        return 0
    

def compute2 (resultat : int, valeurcourante : int, operandes: list[str]) -> int :
    if len(operandes) == 1:
        if valeurcourante * int(operandes[0]) == resultat:
            return resultat

        elif valeurcourante + int(operandes[0]) == resultat:
            return resultat

        elif int(str(valeurcourante) + str(int(operandes[0]))) == resultat:
            return resultat
        
        else:
            return 0

    else:
        suboperandes = operandes[1 : len(operandes)]
        valintermediaire = (valeurcourante if (valeurcourante >= 0) else 1) * int(operandes[0])
        if (resultat == compute2 (resultat, valintermediaire, suboperandes)):
            return resultat

        valintermediaire = (valeurcourante if (valeurcourante >= 0) else 0)  + int(operandes[0])
        if (resultat == compute2 (resultat, valintermediaire, suboperandes)):
            return resultat

        svalintermediaire = (str(valeurcourante) if (valeurcourante >= 0) else "")  + str(int(operandes[0]))
        valintermediaire = int(svalintermediaire)
        if (resultat == compute2 (resultat, valintermediaire, suboperandes)):
            return resultat


        return 0


def part1(data:str):
    parser = tools.cParseFile.cParseFile(data, vscode = "./2025/")
    if not parser.isFileValid():
        raise "Pas de fichier"

    total = 0
    with open(parser.getFile(), "rt", encoding="utf-8") as f :
        sline = f.readline()
        while sline:
            sub_line = sline.split(":")
            if not (len (sub_line) == 2):
                continue

            resultat = int(sub_line[0])
            operandes = sub_line[1].lstrip().split(" ")

            if resultat == compute (resultat, -1, operandes):
                print ("OK")
                total += resultat

            sline = f.readline()
            
    
    print (f"{total:d}") 
    




    


def part2(data:str):
    parser = tools.cParseFile.cParseFile(data, vscode = "./2025/")
    if not parser.isFileValid():
        raise "Pas de fichier"

    total = 0
    with open(parser.getFile(), "rt", encoding="utf-8") as f :
        sline = f.readline()
        while sline:
            sub_line = sline.split(":")
            if not (len (sub_line) == 2):
                continue

            resultat = int(sub_line[0])
            operandes = sub_line[1].lstrip().split(" ")

            if resultat == compute2 (resultat, -1, operandes):
                print ("OK")
                total += resultat

            sline = f.readline()
            
    
    print (f"{total:d}") 
    

print(sys.getrecursionlimit())
sys.setrecursionlimit(15000)

part2("./data/jour7/data1.1")
