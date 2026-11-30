# Bàn giao ClientDraft

`clientdraft/` là bản chơi thử offline của Thiên Linh Ký, viết bằng JavaScript ES modules và Canvas 2D. Nó có mô phỏng riêng, tủ tạo hình, quái, chiêu thức và dữ liệu art nguồn để bóc tách sang game. Client nối máy chủ nằm ở [`client/`](client.md). Khi một yêu cầu nói “client”, xác định bản cần sửa theo lệnh người dùng đang chạy hoặc trang đang mở.

Git đang bỏ qua toàn bộ `clientdraft/` theo [`.gitignore`](../.gitignore). Đường dẫn trong tài liệu lấy gốc repo làm mốc. Trong workspace hiện tại, gốc WSL là `/home/sisu/project-b`. Session ở checkout khác cần được cấp bản sao `clientdraft/` nếu muốn đọc asset và chạy prototype. File tài liệu này thuộc `docs/` và có thể được chuyển cùng repo.

## Bắt đầu nhanh

| Muốn làm gì | Mở hoặc chạy |
| --- | --- |
| Chơi bản offline có nhân vật, quái và chiêu thức | Chạy `node clientdraft/serve.js` từ gốc repo, rồi mở địa chỉ server in ra. Mặc định là `http://127.0.0.1:4173/`, vào Bến Liễu 100 × 100 ở chế độ **Thám hiểm một mình**. |
| Chạy test offline | Từ `clientdraft/`, chạy `npm test`. Từ gốc repo, chạy `node --test clientdraft/test/*.test.js` bằng shell có mở rộng glob. |
| Xem Bến Liễu theo từng khu | Mở [`ben-lieu/index.html`](../clientdraft/assets/starter-village/ben-lieu/index.html). Trang có toàn cảnh, hai góc chiếu và mốc camera cho sinh cảnh, chợ, cầu và cổng. |
| Đi thử Thanh Khê 100 × 100, sông chảy và hồ gợn | Mở [`terrain-kit/demo.html`](../clientdraft/assets/starter-village/terrain-kit/demo.html). Thêm `#khuc-song`, `#ho-tay`, `#ho-bac`, `#ho-reu`, `#rice-fields`, `#nga-re` hoặc `#nga-ba` để mở gần một mốc. |
| Duyệt mẫu làng, hình ghép và bộ tile để chỉnh | Mở [`starter-village/index.html`](../clientdraft/assets/starter-village/index.html) hoặc [`terrain-kit/index.html`](../clientdraft/assets/starter-village/terrain-kit/index.html). |
| Tích hợp Thanh Khê vào client và server chính | Đọc phần [Xuất sang game chính](#xuất-sang-game-chính). |

Bản offline cần Node.js 20 trở lên và dùng server tĩnh cùng Node test runner. `PORT` đổi cổng của [`serve.js`](../clientdraft/serve.js). HTML, mã, ảnh, dữ liệu và tệp Tiled của các trang mẫu dùng chung server. Mở `/assets/starter-village/ben-lieu/index.html` để xem Bến Liễu hoặc `/assets/starter-village/terrain-kit/demo.html` để xem Thanh Khê.

## Luồng chạy của bản offline

| Tệp | Nội dung và điểm bắt đầu |
| --- | --- |
| [`clientdraft/index.html`](../clientdraft/index.html), [`style.css`](../clientdraft/style.css) | Canvas chính và minimap, tủ trang bị, sổ quái, nút chiêu và bố cục giao diện. |
| [`src/main.js`](../clientdraft/src/main.js) | Tạo `World` và `Renderer`, nối nút/phím/con trỏ, chọn vùng và chế độ tải. `run()` dùng `requestAnimationFrame` để cập nhật mô phỏng và vẽ. |
| [`src/world.js`](../clientdraft/src/world.js) | Mô phỏng cố định 30 tick/giây. `enter()` dựng vùng, prop và quái. `move()`, `dash()`, `interact()` xử lý hành vi. `cast()` và các hàm `step*` cập nhật hiệu ứng, va chạm và sát thương. `tick()` tiêu thụ thời gian tích lũy. |
| [`src/render.js`](../clientdraft/src/render.js) | Nạp ảnh, cache nền, nội suy camera và thực thể. `ground()` dựng nền, `paint()` sắp lớp và gọi renderer con, `drawEntity()` vẽ prop, quái hoặc nhân vật theo tọa độ chân/gốc. |
| [`src/village-map.js`](../clientdraft/src/village-map.js) | Nạp trực tiếp `ben-lieu/scene-data.js`, atlas, ảnh prop, mặt nạ nước và hoạt ảnh cổng. Chiếu tọa độ sang hình thoi, cache nền, cung cấp va chạm nước/footprint cho `World.move()` và vẽ cầu dưới nhân vật. |
| [`src/content.js`](../clientdraft/src/content.js) | Hệ phái, cảnh giới, trang bị, danh sách vùng và 108 cấu hình tạo hình. |
| [`src/targeting.js`](../clientdraft/src/targeting.js) | Quy tắc ngắm `SKILL_TARGETS`, tính điểm đích bằng `resolveSkillAim()`, vẽ báo tầm và vùng trúng qua `paintSkillTarget()`. |
| [`src/motion.js`](../clientdraft/src/motion.js) | 16 hướng, ánh xạ góc atlas, pose và các hằng lướt. |

Ở chế độ **Thám hiểm một mình**, vùng đầu tiên là **Bến Liễu**. Map 100 × 100 ô dùng 6.400 × 6.400 đơn vị gốc. Nhân vật xuất hiện ở quảng trường. Renderer dùng cùng địa hình, đạo cụ, mặt nạ nước và bố cục với trang xem thử. WASD di chuyển theo màn hình. Đi bộ và lướt đều kiểm tra footprint, bờ nước và bốn cầu. Nhấn E trên cổng Bắc, Đông, Tây để sang Lạc Hà Trấn, U Linh Lâm hoặc Xích Thảo Nguyên. Về làng từ mục Bến Liễu trong menu **Địa đồ**. Các vùng sinh cảnh của làng hiện chỉ là dữ liệu.

Các vùng cũ và sân diễn tập dùng không gian 2.560 × 1.728. `Renderer.ground()` dựng nền hình thoi 78 × 41, hàng cách 20,5 đơn vị và cache theo khối 512. `STARTER_VILLAGE_SCENERY` và lạch trang trí phục vụ cảnh Thanh Vân Sơn dự phòng khi tải tài nguyên Thanh Khê thất bại. `assets/zone-0.webp` đến `zone-5.webp` là hình địa danh cũ.

Mở bản offline để thao tác WASD, phím mũi tên, chuột phải hoặc chạm điểm đi. Space/Shift để lướt, E để tương tác. Chọn chiêu bằng phím hoặc nút rồi bấm điểm thi triển. Trình đơn chế độ có thám hiểm, 30 bot chạy tự do và đội hình tải cố định 30/50 nhân vật.

Trước camera, renderer đặt khung nhân vật người chơi ở tỉ lệ 2/3 từ ô 96 px, tức khung rộng 64 đơn vị. Riêng ô vẽ thân khoảng 51–56 đơn vị tùy cảnh giới. `World.stepPlayer()` cho tốc độ đi 185 đơn vị/giây ở cả phím và điểm đích. So theo bề ngang tile 78 đơn vị của bản offline, khung rộng khoảng 0,82 tile và tốc độ 2,37 bề ngang tile mỗi giây. Ở Thanh Khê, renderer vẫn vẽ nhân vật theo khung 64 đơn vị màn hình và tính 185 đơn vị màn hình mỗi giây. Khoảng cách quy ra ô phụ thuộc hướng do phép chiếu hình thoi. Lướt tối đa 245 đơn vị trong 0,24 giây và giảm tốc về cuối.

## Sprite nhân vật và quái

| Thành phần | Asset và mã |
| --- | --- |
| Thân người chơi | [`assets/bodies.webp`](../clientdraft/assets/bodies.webp) là góc Đông Nam. Tám góc còn lại dùng `assets/bodies-{east,ese,sse,south,north,nne,northeast,ene}.webp`. Mỗi atlas 5 cột × 4 hàng, ô 96 × 96 px. |
| Trang bị | [`assets/gear.webp`](../clientdraft/assets/gear.webp) là atlas 4 cột × 2 hàng, ô 96 × 96 px. Chỉ số vũ khí, áo vai và quan sức nằm trong `src/content.js`. |
| Lấy đúng thân và chuyển động | `Renderer.rig()` lấy ô `style * 5 + base` và dùng cache đổi màu. `Renderer.paintActor()` ghép trang bị, pose và góc thân. `DIRECTIONS` trong `src/motion.js` ánh xạ 9 atlas thành 16 hướng bằng lật ngang. Chuyển động người chơi dựng bằng pose trong mã. |
| Quái thường, tinh anh và boss | [`src/monster-catalog.js`](../clientdraft/src/monster-catalog.js) có danh mục, kích thước, clip và vùng xuất hiện. [`src/monster-render.js`](../clientdraft/src/monster-render.js), [`src/monster-atlas.js`](../clientdraft/src/monster-atlas.js) và [`src/drawn-monster-render.js`](../clientdraft/src/drawn-monster-render.js) chọn cách vẽ. Atlas tổng là `assets/monsters-normal.webp` và `assets/monsters-boss.webp`. |
| Quái có atlas cử động riêng | Linh Thỏ, Dã Lang, Linh Lộc, Hắc Hùng dùng `assets/monster-{linh-tho,da-lang,linh-loc,hac-hung}.webp` và `src/{rabbit,wolf,deer,bear}-atlas.js`. Mỗi atlas có thông số gốc chân, hướng và pose ở module đi kèm. |
| Xuất sprite quái | Mở **Quái & boss**, chọn loài và cấp, bấm **Tải sprite PNG**. `src/main.js` nối giao diện với exporter trong mã vẽ quái. |

Mã xếp lớp và điểm gắn của renderer là nguồn khi chuyển sprite sang game. Tên ảnh một mình chưa đủ để suy ra thứ tự trang bị hoặc nhịp animation.

## Tra cứu chiêu thức và hiệu ứng

Mỗi hàng ghi tệp dưới `clientdraft/src/` và nhóm ảnh dưới `clientdraft/assets/`. Để thay một chiêu, bắt đầu từ phím và `data-act` trong `index.html`, theo ánh xạ trong `main.js`, rồi kiểm tra các trường tương ứng trong `targeting.js`, `world.js` và `render.js`.

| Phím, chiêu | Module bắt đầu | Asset liên quan |
| --- | --- | --- |
| 1 · Thi triển cơ bản | `world.js`, `targeting.js`, hiệu ứng Canvas trong `render.js` | Mã vẽ hiệu ứng cơ bản |
| 2 · Long kích | `dragon-flight.js`, `dragon-render.js`, `dragon-ground.js`, `dragon-atlas.js` | `skill-dragon*.webp` |
| 3 · Hỏa trận | `targeting.js`, `world.js`, `Renderer.drawFire()` | `skill-fire-ring.webp` |
| 4 · Phượng Hoàng Lửa | `phoenix-flight.js`, `phoenix-render.js`, `phoenix-scorch.js`, `phoenix-vapor.js`, `phoenix-atlas.js` | `skill-phoenix*.webp` |
| 5, 7 · Chung hộ thân, Ném Đông Hoàng Chung | `bell.js`, `bell-ground.js` | `skill-dong-hoang-chung.webp` |
| 6 · Cự Kiếm Khí | `greatsword.js`, `greatsword-ground.js` | `skill-gold-greatsword.webp` và art kiếm liên quan |
| 8 · Trúc Giản Giáp Cốt | `scripture.js` | `skill-scripture-orbit.webp` |
| 9 · Thiên Hỏa Giáng | `skyfire.js` | `skill-skyfire*.webp` |
| 0 · Vạn Hồn Phiên | `soul-banner.js` | `skill-soul-banner*.webp` |
| Q · Thiên Phong Kiếm Vũ | `needle-barrage.js`, `needle-barrage-atlas.js` | `skill-needle-barrage-flight-*.webp` |
| R · Lục Kiếm Trận | `sword-field.js`, `sword-field-render.js`, `sword-field-atlas.js` | `skill-sword-field-flight-*.webp` |
| T · Bát Quái | `bagua.js` | Đồ hình vẽ bằng Canvas |
| Y · Thiên Lôi | `lightning.js`, `lightning-render.js` | `skill-lightning-contact.webp` |
| U · Hàn Liên | `ice-bloom.js`, `ice-bloom-render.js` | Hiệu ứng dựng trong renderer |
| I, O, P · Băng Tiễn, Tứ Băng Cung, Băng Địa Trồi | `ice-arts.js`, `ice-arts-render.js` | Hiệu ứng dựng trong renderer |

Trong `assets/` có cả ảnh runtime và biến thể art. Xem chỗ nạp ảnh trong `Renderer.ready()` và các module atlas để xác định ảnh đang được dùng trước khi thay. Chú ý giữ phép ngắm, vùng sát thương và kích thước hiệu ứng cùng hệ tọa độ.

## Bản đồ Bến Liễu

- [`clientdraft/assets/starter-village/ben-lieu/`](../clientdraft/assets/starter-village/ben-lieu/README.md) là gốc làng mới. `map-bundle.json` chứa bố cục, prop, đường và ba lối ra. `habitats.json` lưu phạm vi vùng và loại dự định xuất hiện. Game và preview đọc `scene-data.js`, `runtime-terrain.png`, `props/` và các mặt nạ nước. Cả hai dùng hiệu ứng nước chung từ `terrain-kit/water-motion.js`.
- `portal-blue.png` là atlas 16 khung, ô 64 × 64. `portal-blue.tsx` là tileset Tiled có hoạt ảnh. Runtime chiếu cổng lên mặt đất hình thoi và dừng nhấp nháy khi hệ thống yêu cầu giảm chuyển động.
- Chạy `python3 clientdraft/tools/build-ben-lieu.py` từ gốc repo để dựng lại bản đồ và các đạo cụ. `build-ben-lieu-props.py` vẽ đạo cụ riêng và atlas cổng. Bản map Tiled ở `ben-lieu/tiled/map.tmj`.
- Khi chuyển sang checkout khác, mang cả thư mục `ben-lieu/`, hai script dựng, `src/village-map.js`, điểm gọi trong `main.js`, `world.js` và `render.js`, cùng `terrain-kit/water-motion.js`. Để dựng lại, cần cả atlas và prop nguồn trong `terrain-kit/`.

## Bản đồ và asset Thanh Khê

Gốc cho bản Thanh Khê mở rộng là [`clientdraft/assets/starter-village/terrain-kit/`](../clientdraft/assets/starter-village/terrain-kit/README.md). Lưới **100 × 100 ô**, mỗi ô **64 × 64 đơn vị**, tổng **6.400 × 6.400**. Đổi chữ nhật/hình thoi chỉ thay phép chiếu trong trang xem thử. Các điểm, va chạm và layer vẫn dùng tọa độ world XY.

| File tương đối trong bộ Thanh Khê | Vai trò |
| --- | --- |
| [`demo.map-bundle.json`](../clientdraft/assets/starter-village/terrain-kit/demo.map-bundle.json) | Nguồn của map mở rộng. Chứa lớp tile, chỉ số atlas, prop và vị trí, anchor, footprint, va chạm, spawn, điểm tương tác và lối ra dự kiến. Giá trị tile `-1` là ô trống. |
| `terrain.png`, `terrain.tileset.json` | Atlas biên tập 128 cột, 14.848 vị trí, ô 64 × 64. Mỗi nền có 8 hướng nét × 4 vị trí. Mỗi mặt nạ góc, chốt và nhóm viền có 32 biến thể. `terrain-kit.json` ghi nhóm và ID từ 0. Đọc số cột từ metadata khi cắt tile. Giữ atlas và TSX cùng phiên bản. |
| `edgeRims`, `cornerRims` trong `terrain-kit.json` | Tám nhóm viền mới. Nhóm theo cạnh gồm đường viền đá/cỏ và suối viền cỏ/sỏi, nối N/E/S/W. Nhóm theo góc gồm sỏi giữa cỏ và đất/cát, đá viền sân, cỏ dày ven nước và cỏ quanh ruộng. Chọn cùng mặt nạ cho nền và viền nếu xếp hai lớp. |
| `junctions` trong `terrain-kit.json` | 128 bố cục giao ba vật liệu tại bốn góc, mỗi bố cục có 8 dáng. Vẽ trên một lớp riêng. Thứ tự góc NW, NE, SW, SE. |
| `runtime-terrain.png` | Bản rút gọn riêng cho game và preview Canvas, 32 px ảnh nguồn mỗi ô. `scene-data.js` dùng ID của atlas này; `demo.map-bundle.json` và Tiled dùng ID atlas 64 px. Chuyển hai tệp runtime cùng nhau. |
| `props/` | Ảnh PNG trong suốt. Các sprite nhà dân, quán trọ, nhà trưởng thôn, giếng, cầu, đèn và ao nhỏ dùng mẫu [chibi hiện hành](../clientdraft/assets/starter-village/terrain-kit/chibi-props.webp). Đọc `anchor_px`, `scale`, `footprint`, `sortY` và quy tắc lớp từ bundle. Cầu có thể vẽ dưới chân người để đi qua. |
| [`farm-kit.tsx`](../clientdraft/assets/starter-village/terrain-kit/farm-kit.tsx), `farm-kit.png` | Tileset ruộng riêng 64 × 64, 512 ô đất/mép/góc và 128 ô cây con theo bốn giai đoạn. Bản Thanh Khê ghép chúng trong hai lớp `farm-soil` và `farm-crops`. |
| `demo-materials.png` | Mặt nạ va chạm nước của bản preview. Mặt cầu có lối đi. |
| `demo.html`, `scene-data.js`, `water-motion.js` | Trang chạy Canvas. `scene-data.js` là dữ liệu sinh ra cho trang, có cấu hình `waterMotion`, mốc camera và các dải va chạm nước. `water-motion.js` vẽ sông chảy dọc tuyến và hồ gợn. |
| `river-motion-mask.png`, `lake-motion-mask.png`, `shallow-motion-mask.png` | Các mask alpha cho lớp hiệu ứng. Giữ cùng `scene-data.js` khi chuyển renderer nước. |
| `tiled/map.tmj`, `tiled/map.embedded.tmj` | Bản Tiled lưới chữ nhật. Giữ các TSX và `tiled/images/` cùng thư mục. Nền của bản xuất toàn map là ảnh tĩnh. |
| `water-tiled.zip`, `water-tiled/` | Hai TSX nước động dùng lại được trong Tiled, atlas PNG và bản ghép thử `water-demo.tmx`. Gói này khác hiệu ứng nước liên tục trong demo Canvas. |
| `bundle-qa.json`, `navigation/`, `tiled/export-report.json` | Kết quả xác thực bundle, điều hướng và đối chiếu bản xuất Tiled. |
| `source.png`, `lake-source.png`, `river-source.png` và prompt kèm | Ảnh đầu vào để dựng lại atlas. |

Trang `terrain-kit/demo.html` gọi [`starter-village/thanh-khe-100/preview.js`](../clientdraft/assets/starter-village/thanh-khe-100/preview.js) để hiển thị, điều khiển camera, di chuyển và va chạm. Giữ đúng quan hệ hai thư mục nếu muốn mở nguyên trang preview ở checkout khác. Bản thử atlas nước động từng ô đã được xóa khỏi workspace. Bản bàn giao Canvas hiện dùng nước liên tục.

Hai nhóm map cũng nằm dưới `starter-village/`:

- Các bundle Thanh Khê, Liễu Giang và Phong Sơn cỡ **40 × 27** ô có bản nhiều chi tiết và bản giản nét `-simple`. Chọn trong [`starter-village/index.html`](../clientdraft/assets/starter-village/index.html).
- [`starter-village/thanh-khe-100/`](../clientdraft/assets/starter-village/thanh-khe-100/README.md) là bố cục Thanh Khê 100 × 100 trước bản địa hình mở rộng. Dữ liệu nguồn ở `map-bundle.json` và cũng là đầu vào của trình dựng bản mở rộng.

## Xuất sang game chính

[`clientdraft/tools/bundle-to-world.py`](../clientdraft/tools/bundle-to-world.py) chuyển art map mở rộng từ `terrain-kit/` sang định dạng mà server và `client/` dùng. Từ gốc repo, lệnh là `python3 -I clientdraft/tools/bundle-to-world.py`. Lệnh ghi đè các tệp đầu ra sau:

- `.world/world-thanh-khe.json` (không commit) cho cấu hình máy chủ, có địa hình va chạm và spawn.
- `client/public/assets/map/thanh-khe.json`, `terrain.webp` và `props/*.webp` cho client kết nối server.

Bộ chuyển dùng ô va chạm 16 đơn vị, đánh dấu lòng nước sâu và footprint, rồi chừa lối đi qua cầu. Preview Canvas có mặt nạ và mã nước riêng. Khi chuyển phần nước động vào game chính, đọc `scene-data.js`, `water-motion.js` và ba mask để lấy đường dòng, vùng hồ và cách ghép lớp. Xem [`docs/client.md`](client.md) và [`docs/world_file.md`](world_file.md) để biết cách chạy client và server chính.

## Công cụ tạo asset

| Mục đích | Tệp trong `clientdraft/tools/` |
| --- | --- |
| Nén các contact sheet thành atlas thân, gear, tile, landmark và art gốc | `build_assets.py`. Dùng `--help` để xem đúng cờ của từng nguồn. |
| Quái tổng và rig pose | `build-monsters.py`, `monster_sprite_frames.py`. |
| Atlas quái riêng | `build-rabbit.py`, `build-wolf.py`, `build-deer.py`, `build-bear.py`. |
| Atlas chiêu bay và nguồn minh họa | `pack_phoenix_atlas.py`, `{dragon,phoenix,needle-barrage,sword-field}-illustration.js`. Máy đóng atlas nhận một thư mục có `frames.json` và khung PNG đã cắt. |
| Dải hình Vạn Hồn Phiên và Thiên Hỏa | `build-soul-banner.py`, `build-skyfire-flow.py`. |
| Các mẫu làng và Thanh Khê 100 × 100 ban đầu | `build-starter-village.py`, `build-thanh-khe-100.py`. |
| Atlas địa hình và bản mở rộng | `build-terrain-kit.py` trước `build-terrain-demo.py`. Khi xuất Tiled lại bằng generate2dmap, dùng thêm `build-terrain-demo.py --attach-terrain-sets` để gắn nhóm vẽ địa hình vào bản xuất. |
| Atlas chibi chạy ở cổng 4173 | [`clientdraft/assets/village-chibi.webp`](../clientdraft/assets/village-chibi.webp) và [`src/village-chibi-atlas.js`](../clientdraft/src/village-chibi-atlas.js) được nạp trong `Renderer.ready()`. Từ gốc repo, chạy `python3 clientdraft/tools/build-chibi-props.py` để đóng gói từ các PNG chibi đã có. |
| Đạo cụ chibi Thanh Khê | `build-chibi-props.py` được gọi bởi `build-terrain-demo.py` để cắt `chibi-source/houses.png` và `chibi-source/props.png`, giữ khung và điểm neo của bundle. `chibi-source/manifest.json` ghi ô nguồn và hash. |
| Ruộng nhiều ô | `build-farm-tiles.py` được gọi bởi `build-terrain-kit.py`. Script vẽ luống phẳng nối biên và cụm mạ bằng nét ngắn. Bảng màu và họa tiết của atlas dựa trên nền Canvas ở `src/render.js`. Ở cổng 4173, `Renderer.ground()` vẽ `assets/farm-kit.webp` theo bố cục `src/starter-farm.js` rồi cache cùng nền. Các dấu cỏ và đất trên nền Canvas chọn ổn định trong 8 hướng, 2 vị trí. |
| Tile nước động gốc của Tiled | `build-tiled-water.py`. Sau khi dựng, đóng lại ZIP từ thư mục `water-tiled/` nếu cần bàn giao một file. |
| Bản đồ cho client chính và server | `bundle-to-world.py`. |

Script art có thể cần Pillow, NumPy, SciPy hoặc dữ liệu đầu vào ngoài repo. Kiểm tra tham số và đầu ra trước khi chạy vì nhiều script tạo lại atlas và metadata cùng lúc. Nếu sửa art sinh tự động, sửa ở nguồn hoặc script tạo ra nó và đồng bộ bản xuất có liên quan.

## Kiểm tra và cập nhật tài liệu

- `test/world.test.js` kiểm tra mô phỏng, tải, hướng, chuyển động và một số chiêu. `test/targeting.test.js` kiểm tra ngắm. `test/monsters.test.js` kiểm tra quái và các clip riêng.
- `test/{bell,ice-arts,ice-bloom,lightning,sword-field}.test.js` đi theo từng nhóm chiêu.
- Test Node chạy logic offline. Khi đổi renderer hoặc atlas, mở trang tương ứng để kiểm tra khung, lớp và điểm neo. Khi đổi map, kiểm tra lại hai cầu, lối ra, route và bản xuất Tiled nếu có thay đổi dữ liệu liên quan.
- Nếu một thay đổi làm tài liệu này sai hoặc thiếu thông tin cho agent tiếp theo, cập nhật mục tương ứng trong cùng thay đổi. Đặc biệt chú ý lệnh chạy, đường dẫn, tên entry point, định dạng atlas, kích thước, script sinh asset, nguồn dữ liệu và trạng thái tích hợp. Cập nhật README chuyên đề của asset khi quy trình riêng của nó thay đổi. Quy tắc này được lưu ở [`AGENTS.md`](../AGENTS.md).

