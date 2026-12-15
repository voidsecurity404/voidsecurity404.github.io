# CTF Progress — holat kuzatuvi (ctf_learn_pentest skill shu faylni o'qiydi)

Bu fayl mashina yechish jarayonining joriy holatini saqlaydi. Yangi chatda
`ctf_learn_pentest` skill avval shu faylning `CURRENT` blokini o'qib, qayerda
qolganimizni aniqlaydi. **Har bosqichdan keyin yangilanadi va push qilinadi.**

Holat belgilari: `🆕 Boshlanmagan` · `🔄 Jarayonda` · `✅ Tugatilgan`

<!-- CURRENT:START -->
- **Joriy/oxirgi mashina:** Mr-Robot (VulnHub)
- **Holat:** 🔄 Jarayonda (boshlandi 2026-12-07)
- **Qaysi bosqichda:** Setup tugadi — mrRobot.ova import, host-only vboxnet0, ishlayapti, IP topildi. Keyingi: nmap recon.
- **Nishon IP / tarmoq:** 192.168.56.106 · host-only `vboxnet0` · hujumchi 192.168.56.1
- **Keyingi qadam:** `sudo nmap -sC -sV -p- -T4 192.168.56.106` — portlar/xizmatlar
- **Topilgan ma'lumotlar (joriy ish uchun):** IP=192.168.56.106; VM "Mr-Robot" (RAM 512MB), internetsiz. Easy, web-focused, 3 flag (key-1,2,3).
- **Izoh:** DC-3 (Joomla, medium) o'chirildi/to'xtatildi — user oson web mashinada web pentestni mustahkamlamoqchi. Mr-Robot zanjir: robots.txt -> wordlist (fsocity.dic) -> WP login brute (wpscan/hydra) -> theme editor PHP shell (RCE) -> daemon/robot user -> SUID nmap privesc -> root. 3 flag.
<!-- CURRENT:END -->

## Mashinalar jadvali

| # | Mashina | Platforma | Holat | Flaglar | Report |
|---|---------|-----------|-------|---------|--------|
| 1 | DC-1 | VulnHub | ✅ Tugatilgan | 5/5 | [01-dc1-vulnhub-drupalgeddon2-to-root.md](01-dc1-vulnhub-drupalgeddon2-to-root.md) |
| 2 | DC-2 | VulnHub | ✅ Tugatilgan | 5/5 | [02-dc2-vulnhub-wordpress-rbash-git-to-root.md](02-dc2-vulnhub-wordpress-rbash-git-to-root.md) |
