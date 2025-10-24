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

# Les niveaux sont tous en augmentation ou en diminution.
# Deux niveaux adjacents diffèrent d'au moins un et d'au plus trois.

UNKNOWN : int = 0
INITIATING : int = 1
CROISSANT : int = 2
DECROISSANT : int = 3
MAX_STEP: int = 4

def part1():
    parser = tools.cParseFile.cParseFile("./data/jour3/data1.2", vscode = "./2025/")
    if not parser.isFileValid():
        raise "Pas de fichier"

    with open(parser.getFile(), "rt", encoding="utf-8") as f :
        line = ""
        sline = f.readline()
        while sline:
            sline = sline.removesuffix ("\n")
            line += sline
            sline = f.readline()

        res = 0
        print (line)
        for matches in re.findall("mul\(\d{1,3},\d{1,3}\)", line) :
            print (matches)
            regex = r"mul\((\d+),(\d+)\)"
            matches = re.finditer(regex, matches, re.IGNORECASE)
            a = 0
            b = 0
            for _, match in enumerate(matches, start=1):
                a  = int(match.group(1))
                b  = int(match.group(2))
                res += a * b

        print (f"res: {res}")
            
def part2():
    parser = tools.cParseFile.cParseFile("./data/jour3/data1.2", vscode = "./2025/")
    if not parser.isFileValid():
        raise "Pas de fichier"

    with open(parser.getFile(), "rt", encoding="utf-8") as f :
        line = ""
        sline = f.readline()
        while sline:
            sline = sline.removesuffix ("\n")
            line += sline
            sline = f.readline()

        res = 0
        print (line)

        listStr = line.split("don't()")
        newline = listStr[0]
        for i in range (1, len(listStr), 1):
            xx = listStr[i].split("do()")
            for j in range (1, len(xx), 1):
                newline += xx[j]

        line = newline
        for matches in re.findall("mul\(\d{1,3},\d{1,3}\)", line) :
            print (matches)
            regex = r"mul\((\d+),(\d+)\)"
            matches = re.finditer(regex, matches, re.IGNORECASE)
            a = 0
            b = 0
            for _, match in enumerate(matches, start=1):
                a  = int(match.group(1))
                b  = int(match.group(2))
                res += a * b

        print (f"res: {res}")
            

part2()