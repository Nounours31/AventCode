from pathlib import Path
import os



class cParseFile:
    def __init__(self, sFile, vscode = "prefix"):
        p =  Path(sFile)
        self.isOK = False
        if p.exists() and p.is_file() :
            self.sFile = sFile
            self.isOK = True
        else:
            print (f"curdir: {os.getcwd()} - Pas de fichier >{sFile}<")
        
        if not self.isOK:
            p =  Path(vscode + sFile )
            if p.exists() and p.is_file() :
                self.sFile = vscode + sFile
                self.isOK = True
            else:
                print (f"fcurdir: {os.getcwd()} - Pas de fichier >{vscode + sFile}<")

        if not self.isOK:
            print (os.getcwd())
            print ("No File ...")

    def isFileValid(self):
        return self.isOK
    
    def getFile(self):
        return self.sFile
    
    def asListOfLine(self):
        with open(self.sFile, 'r', encoding='utf-8') as fichier:
            lignes = fichier.readlines()
        return lignes

    def asListOfStruct(self, o):
        retour = []
        with open(self.sFile, 'r', encoding='utf-8') as fichier:
            ligne = fichier.readline()
            while ligne:
                retour.append (o.parse(ligne))
                ligne = fichier.readline()
        return retour
