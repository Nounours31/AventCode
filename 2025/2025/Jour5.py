import os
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

class cPathOfPageUpdate:
    def __init__(self):
        self.allPath = []
        self.allCellPath = []
    
    def addPath(self, s: str):
        self.allPath.append(s)

    def convertStringPathToCellPath(self, g: cGraph):
        i = -1
        for s in self.allPath:
            cells = []
            for cellId in s.split (","):
                cellId = cellId.replace(" ", "")
                c = g.getCellById(cellId)
                cells.append(c)

            self.allCellPath.append(cells)
        self.allPath = []
    
    def getAllPath (self):
        return self.allCellPath

    @staticmethod
    def printAPath (p: list):
        retour = "<"
        for iCellsInPath in p:
            retour += (str(iCellsInPath) + ", ")
        return retour
    
    def __str__(self):
        retour : str = "[\n"
        i = 0
        for iPath in self.allCellPath:
            retour += f"{i:03d} = {cPathOfPageUpdate.printAPath(iPath)} \n"
            i += 1
        retour += "]"
        return retour




def part1(data:str):
    parser = tools.cParseFile.cParseFile(data, vscode = "./2025/")
    if not parser.isFileValid():
        raise "Pas de fichier"

    p: cPathOfPageUpdate = cPathOfPageUpdate()
    g : cGraph = cGraph()
    with open(parser.getFile(), "rt", encoding="utf-8") as f :
        sline = f.readline()
        while sline:
            sline = sline.removesuffix("\n")
            if "|" in sline:
                regex = r"(\d+)\|(\d+)"
                matches = re.finditer(regex, sline, re.IGNORECASE)
                a = 0
                b = 0
                for _, match in enumerate(matches, start=1):
                    a  = int(match.group(1))
                    b  = int(match.group(2))

                    cA = None
                    if g.containsId(a):
                        cA = g.getCellById(a)
                    else:    
                        cA = cCell(a)

                    cB = None
                    if g.containsId(b):
                        cB = g.getCellById(b)
                    else:    
                        cB = cCell(b)

                    g.arc (cA, cB)
            if "," in sline:
                p.addPath (sline)

            sline = f.readline()
    p.convertStringPathToCellPath(g)
    
    print (f"Nb cell in graph: {g.getNbCell()} - Nb roots: {g.getNbRoot()} - Nb arcs: {g.getNbArc()}")
    #print (str(p))
    #g.print_graph(g.getRoots()[0])
    #g.print_tree(g.getRoots()[0])


    nbPath : int = 0
    nbPathKO : int = 0
    sommeDesMilieux : int = 0
    for onePathOfPageUpdate in p.getAllPath():
        # print (f"Start Analyse: {cPathOfPageUpdate.printAPath (onePathOfPageUpdate)}")
        nbPath += 1
        isPathOk = True
        msg = ""

        # a une cell donnee Ci, pour toutes les cell Cj suivate dans la liste il existe une regle Ci|Cj
        taillePath : int = len(onePathOfPageUpdate)
        for i in range (0, taillePath, 1):
            for j in range (i+1, taillePath, 1):
                if not g.aPourEnfant(onePathOfPageUpdate[i], onePathOfPageUpdate[j]):
                    isPathOk = False
                    msg = f"\t------       Ordre incorrect entre {str(onePathOfPageUpdate[i])} -> {str(onePathOfPageUpdate[j])}"
                    break
            if not isPathOk:
                break

        if isPathOk:
            print (f"\t++++++ Path OK {cPathOfPageUpdate.printAPath (onePathOfPageUpdate)}")
            indiceDuMilieu = int((taillePath - 1) / 2)
            valeurDuMilieu = onePathOfPageUpdate[indiceDuMilieu].getIdAsInt()
            sommeDesMilieux += valeurDuMilieu
        else:
            print (f"\t------ Path KO {cPathOfPageUpdate.printAPath (onePathOfPageUpdate)}\n{msg}")
            nbPathKO += 1

    print (f"Somme:{sommeDesMilieux} -- {nbPathKO}/{nbPath} <=> Pathes KO/Total")


def part2_checkPath(g:cGraph, onePathOfPageUpdate : list) -> tuple[bool, str]:
    # print (f"Start Analyse: {cPathOfPageUpdate.printAPath (onePathOfPageUpdate)}")
    isPathOk = True
    isPathOkV2 = False
    msg = ""

    # a une cell donnee Ci, pour toutes les cell Cj suivate dans la liste il existe une regle Ci|Cj
    taillePath : int = len(onePathOfPageUpdate)
    for i in range (0, taillePath, 1):
        for j in range (i+1, taillePath, 1):
            if not g.aPourEnfant(onePathOfPageUpdate[i], onePathOfPageUpdate[j]):
                isPathOk = False
                msg = f"\t------       Ordre incorrect entre {str(onePathOfPageUpdate[i])} -> {str(onePathOfPageUpdate[j])}"
                break
        if not isPathOk:
            break
    
    newonePathOfPageUpdate = []
    if not isPathOk:
        jecontinueareparer = True
        for c in onePathOfPageUpdate:
            newonePathOfPageUpdate.append(c)

        taillePath : int = len(newonePathOfPageUpdate)
        nbPermutationpossible = taillePath ** 2
        nbPermutation = 0
        while jecontinueareparer:
            isPathOkV2 = True
            taillePath : int = len(newonePathOfPageUpdate)
            for i in range (0, taillePath, 1):
                for j in range (i+1, taillePath, 1):
                    if not g.aPourEnfant(newonePathOfPageUpdate[i], newonePathOfPageUpdate[j]):
                        isPathOkV2 = False
                        msg = f"\t------       Ordre incorrect entre {str(newonePathOfPageUpdate[i])} -> {str(newonePathOfPageUpdate[j])} ==> je permute i et j"
                        print (msg) 
                        w : cCell = newonePathOfPageUpdate[i]
                        newonePathOfPageUpdate[i] = newonePathOfPageUpdate[j]
                        newonePathOfPageUpdate[j] = w
                        nbPermutation += 1
                        break
                if not isPathOkV2:
                    break
            if (nbPermutationpossible < nbPermutation) or (isPathOkV2):
                jecontinueareparer = False
                
    valeurDuMilieu = 0
    if isPathOk:
        indiceDuMilieu = int((taillePath - 1) / 2)
        valeurDuMilieu = onePathOfPageUpdate[indiceDuMilieu].getIdAsInt()
        # return (isPathOk, msg, valeurDuMilieu)
        return (isPathOk, msg, 0)

    if isPathOkV2:
        indiceDuMilieu = int((taillePath - 1) / 2)
        valeurDuMilieu = newonePathOfPageUpdate[indiceDuMilieu].getIdAsInt()
        return (isPathOkV2, msg, valeurDuMilieu)
    


def part2(data:str):
    parser = tools.cParseFile.cParseFile(data, vscode = "./2025/")
    if not parser.isFileValid():
        raise "Pas de fichier"

    p: cPathOfPageUpdate = cPathOfPageUpdate()
    g : cGraph = cGraph()
    with open(parser.getFile(), "rt", encoding="utf-8") as f :
        sline = f.readline()
        while sline:
            sline = sline.removesuffix("\n")
            if "|" in sline:
                regex = r"(\d+)\|(\d+)"
                matches = re.finditer(regex, sline, re.IGNORECASE)
                a = 0
                b = 0
                for _, match in enumerate(matches, start=1):
                    a  = int(match.group(1))
                    b  = int(match.group(2))

                    cA = None
                    if g.containsId(a):
                        cA = g.getCellById(a)
                    else:    
                        cA = cCell(a)

                    cB = None
                    if g.containsId(b):
                        cB = g.getCellById(b)
                    else:    
                        cB = cCell(b)

                    g.arc (cA, cB)
            if "," in sline:
                p.addPath (sline)

            sline = f.readline()
    p.convertStringPathToCellPath(g)
    
    print (f"Nb cell in graph: {g.getNbCell()} - Nb roots: {g.getNbRoot()} - Nb arcs: {g.getNbArc()}")
    #print (str(p))
    #g.print_graph(g.getRoots()[0])
    #g.print_tree(g.getRoots()[0])


    nbPath : int = 0
    nbPathKO : int = 0
    sommeDesMilieux : int = 0
    for onePathOfPageUpdate in p.getAllPath():
        (isPathOk, msg, valeurDuMilieu) = part2_checkPath(g, onePathOfPageUpdate)            

        if isPathOk:
            print (f"\t++++++ Path OK {cPathOfPageUpdate.printAPath (onePathOfPageUpdate)} === Milieu: {valeurDuMilieu}")
            sommeDesMilieux += valeurDuMilieu
        else:
            print (f"\t------ Path KO {cPathOfPageUpdate.printAPath (onePathOfPageUpdate)}\n{msg}")
            nbPathKO += 1

    print (f"Somme:{sommeDesMilieux} -- {nbPathKO}/{nbPath} <=> Pathes KO/Total")

part2("./data/jour5/data1.2")
