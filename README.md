## Beta
This is a beta so people can try out the backend see if there are any issues and i can fix them its unrelastic for me to be testing every single version/feature but in general Diamene should work atleast from testing from 1.10 to latest,
there will be some things/features missing but they will be added eventually.

*shouldnt need saying but there will be bugs, thats to be expected*

## About Diamene
Diamene is a rewrite of the NeoniteV2 backend but in golang

## Features
Config file:
- Change the timeline refresh interval/Item Shop Refresh
- Keychain
- S13 Water Levels
- CH1S10 Beacons
- Various Other Map Changes aswell


Party Chat Commands(latest - 27.11(maybe lower)):
- !pirateshopaccess - Triggers the Pirate Shop Access pop up
- !givecosmetic :cosmeticid - gift your self a chosen cosmetic (Example: !givecosmetic AthenaCharacter:Character_JadeTowelGloss)
- !setvbucks :numberHere - Set the number of vbucks you have (Example: !setvbucks 900000)
- !addeventflag :flaghere - add an EventFlag to the timeline (Example: !addeventflag heard0stone78hole65stick178feet)
- !removeeventflag :flaghere - remove and EventFlag (Example: !removeeventflag heard0stone78hole65stick178feet)

## Shop Files for different versions:
- "Shopv1.json" | fortnite "Cert" - Ch1S6(6.31)
- "ShopV2.json" | Chapter 1(7.00) - Chapter 4(26.20)
- "ShopV3.json" | Chapter 4(26.30) - Chapter 5(30.00)
- "ShopV4.json" | Chapter 5(30.10+)


## Experimental Custom Routes
You can set up/add your own custom routes in "customRoutes/custom_routes.go" file note: that any duplicate routes that may already be in the backend will not currently work though i wouldnt mind some feedback on this even though it may be quite limiting currently.
FYI: it uses the gin web framework https://github.com/gin-gonic/gin


## Why is there 4+ detections on Virus Total?
The Diamene Exe is packed with [UPX](https://upx.github.io) to make the overall file size smaller you can unpack the exe with upx by using the "upx.exe -d :filename" command to unpack it and run through Virus Total
it will be 0 https://www.virustotal.com/gui/file/7a1457d418c906cfec4bbed333fd370b2afcf748f8ee50a9825675361d770af9?nocache=1
