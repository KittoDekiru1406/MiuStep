# MiuStep · Kết quả kiểm thử

## 01/01/2027 · Pet ngủ và độ trong suốt

Đo trên M1 Pro đang dùng pin, một luồng Go. Bản đo AppKit dùng Bobtail 96 điểm ở tỉ lệ 2× với mũi tên hệ thống, không bật âm thanh. Dùng cửa sổ trong suốt và tọa độ mô phỏng. Không mở thiết lập, đăng ký phím hoặc quan sát chuột thật. Mỗi nhóm chạy theo thứ tự cũ, mới, mới, cũ. CPU là phần trăm một lõi. Công suất là ước tính cho tiến trình từ `ri_energy_nj`. Các lượt ngắn chỉ dùng để so cùng tải, chưa đo thời lượng pin hoặc chi phí hiển thị thật.

### Sau khi ngủ

Ở Auto với độ hiển thị 100%, dừng rê sau 0,25 giây rồi đo từ giây 11 đến 20. Cả bốn lượt đều gửi 4 ảnh/giây. Bản mới dùng lại ảnh sau khi đủ tám khung. CPU trung bình giảm khoảng 65%, footprint trung bình tăng 0,51 MiB. Không suy ra mức giảm tương ứng cho cả máy.

| Bản | CPU | Đánh thức do ngắt/s | mW | Footprint (MiB) |
| --- | ---: | ---: | ---: | ---: |
| Cũ | 0,743% | 78,33 | 2,24 | 12,09 |
| Mới | 0,239% | 20,46 | 0,40 | 12,61 |
| Mới | 0,281% | 21,55 | 0,44 | 12,44 |
| Cũ | 0,750% | 82,88 | 2,30 | 11,95 |

`TestSleepCycle` so từng byte giữa chu kỳ đầu và lần phát lại cho sáu pet ở độ hiển thị 67%. Tám vùng ảnh chiếm 0,37–0,41 MiB ở 192 px và 1,36–1,50 MiB ở 368 px trong tư thế thử. `TestSleepInvalidation` đưa mẫu rê, bấm và cuộn vào sau khung vừa phát lại 1 ms trên đồng hồ giả lập, kiểm tra kết quả so với vẽ trực tiếp. Thời điểm đưa mẫu vào không phải thời gian phản hồi của màn hình. Ảnh trên 384 px vẫn dựng trực tiếp.

### Khi rê ở độ hiển thị 67%

Đường elip mô phỏng 120 mẫu/giây ở 192 px. Lấy trung vị ba lượt cho mỗi bản, mỗi lượt 600 mẫu. Không cấp phát heap trong vòng đo. Cột thời gian tính cả những mẫu chỉ đổi vị trí. Phép đo này chưa gồm cửa sổ hoặc hệ điều hành.

| Chế độ | Tư thế/s | Thời gian trung bình mỗi mẫu cũ → mới (ms) | p95 cũ → mới (ms) |
| --- | ---: | ---: | ---: |
| Smooth | 120 | 0,477 → 0,368 | 0,522 → 0,421 |
| Balanced | 60 | 0,240 → 0,183 | 0,508 → 0,395 |
| Battery saver | 30 | 0,122 → 0,091 | 0,506 → 0,384 |

```sh
go test -p 1 -cpu 1 -run 'TestSleep|TestOpacity' -bench '^BenchmarkTranslucentMotion$/120Hz' -benchtime=600x -count=3 -benchmem ./cmd/miustep
```

Đo riêng vòng AppKit ở Battery saver, vẫn ở mức 67%. Sau một giây khởi động, đo chín giây mỗi lượt. CPU và khoảng gửi còn dao động giữa hai lượt đối chứng. Chưa đủ bằng chứng cho kết luận CPU khi rê giảm ổn định trên toàn ứng dụng. Mục tiêu dưới 10% một lõi và p95 khoảng gửi 8,33 ms ở 120 Hz vẫn chưa đạt.

| Bản | CPU | Vị trí/s | Ảnh/s | Khoảng gửi p95 / p99 (ms) |
| --- | ---: | ---: | ---: | ---: |
| Cũ | 11,96% | 113,5 | 30,12 | 16,78 / 21,70 |
| Mới | 10,92% | 113,3 | 29,99 | 16,31 / 22,06 |
| Mới | 12,21% | 114,1 | 29,99 | 16,27 / 22,74 |
| Cũ | 12,23% | 116,1 | 30,00 | 15,00 / 20,68 |

### Bộ nhớ qua nhiều lần thức và ngủ

`TestEngineDay` hoàn thành 480 chu kỳ trong 68,62 giây, mỗi phút mô phỏng đều kiểm tra đã phát lại ảnh khi ngủ. Cả 284.160 mẫu của tám giờ mô phỏng đều gửi khung. Heap Go sau thu gom rác là 1.735.912 byte ở giờ đầu, sau đó 1.735.976 byte ở cả bảy mốc còn lại. Mức giữ lại cao hơn khoảng 0,50 MiB so với bản trước trong cùng bài thử. Cần chạy dài trên desktop thật để kiểm tra thêm bộ nhớ cửa sổ, thiết bị âm thanh và trình điều khiển.

### Hệ điều hành

Ubuntu ARM64, Xvfb có compositor trong container giới hạn 0,85 CPU và 384 MiB, màn hình 1024 × 768, Battery saver. Một lượt đo khoảng 11,18% một lõi khi rê, 2,05% khi đã ngủ, 1,79% khi giảm chuyển động và 0,39% khi ẩn. RSS 12,62–12,70 MiB. Live performance ghi 59,93 vị trí/s, 31,30 tư thế/s, 179 khoảng gửi với p95 25,60 ms và p99 28,16 ms. Kết quả phụ thuộc lịch chạy máy ảo. Chưa kiểm Linux trên phần cứng riêng.

`tests/x11.sh` để con trỏ yên 11,5 giây rồi kiểm tra pet đổi vị trí trong cửa sổ kiểm 140 ms. Đã qua kiểm tra thức dậy, nút và cuộn, kéo tệp, chọn chữ, đổi cỡ, dấu bấm, tạm dừng và treo. Trên Windows x64, ARM64 và x86 mới kiểm tra tĩnh, biên dịch ứng dụng và các tệp chạy thử. Cần chạy trên Windows 10 và 11, gồm touchpad và chuyển màn hình khác DPI.

## 01/01/2027 · Chiếu màu lông theo hàng và dùng lại âm thanh

Đối chứng với bản đã có chỉ số Active gap. Thiết lập M1 Pro cắm sạc, một luồng Go, Bobtail 96 điểm ở tỉ lệ 2× trong thử nghiệm AppKit. Các lệnh trong [hướng dẫn đóng góp](../CONTRIBUTING.md#extended-engine-and-audio-checks) cho phép thử riêng mô phỏng và âm thanh.

### Khung hình

So 1.800 ảnh BGRA theo quy trình bên dưới. Các byte khớp ở cả năm cỡ. Trung vị năm lượt `BenchmarkCursor` xen kẽ, 120 mẫu mỗi cỡ, sáu nhân vật, không cấp phát heap trong đoạn đo.

| Cỡ (px) | Trung bình cũ → mới (ms) | p95 cũ → mới (ms) |
| --- | ---: | ---: |
| 96 | 0,766 → 0,703 | 1,278 → 1,176 |
| 144 | 0,801 → 0,721 | 1,324 → 1,189 |
| 192 | 0,432 → 0,403 | 0,684 → 0,640 |
| 368 | 1,466 → 1,369 | 2,270 → 2,120 |

Ở đầu vào cố định 120 Hz, hai lượt 600 mẫu cho mỗi chế độ đều có p95 dưới 0,38 ms. Smooth dựng 120 tư thế/giây, Balanced 60, Battery saver 30. Đây là thời gian của Go khi chạy liên tục, chưa bao gồm gửi cửa sổ.

### Âm thanh

So 18 âm ở mức 0, 1, 29, 55 và 100. Cả 90 WAV giống từng byte. Đo riêng bước chuẩn bị dữ liệu của tap, stride, dash và meow lặp lại. Trung vị ba lượt 400 lần, tạo mới mất khoảng 1,02 ms mỗi lần và cấp phát một lần, trước đây chín lần. Tìm lại và đưa đoạn đã có lên đầu bộ nhớ đệm mất khoảng 13 ns, không cấp phát. Phép đo không bao gồm khởi tạo thiết bị, giải mã hoặc thời gian nghe được âm đầu tiên.

### Toàn ứng dụng

Đầu vào elip tổng hợp, cửa sổ AppKit trong suốt và giữ con trỏ hệ thống. Hai lượt mỗi cấu hình, 9 giây rê sau một giây khởi động, đảo thứ tự bản cũ và mới. CPU theo một lõi. Khi bật tiếng, bộ phát riêng có âm lượng đầu ra bằng 0. Mỗi lượt đó nhận 16 thông báo phát thành công, bản mới tổng hợp tiếng bước chân một lần thay vì 16 lần.

| Balanced | CPU cũ | CPU mới | Khoảng gửi p95 cũ → mới (ms) |
| --- | ---: | ---: | ---: |
| Tắt tiếng | 18,63–18,85% | 17,10–19,19% | 15,34–16,37 → 14,64–15,13 |
| Bật tiếng | 18,48–19,69% | 16,62–18,38% | 17,59–18,20 → 15,30–17,25 |

Một lượt Battery saver mới đạt 116,8 vị trí/s và 30,03 tư thế/s. CPU 12,96% khi rê, 1,08% khi ngủ và 0,10% khi tạm ẩn. p95 khoảng gửi khi rê là 14,17 ms. CPU khi tắt tiếng dao động giữa các lượt. Cần chạy lại trên thiết bị đích để đánh giá pin, độ trễ đầu vào và nhịp hiển thị. Chưa đạt ngân sách 10% CPU khi rê và 8,33 ms mỗi khung ở 120 Hz.

### Mô phỏng tám giờ

`TestEngineDay` chạy 480 chu kỳ trên đồng hồ ảo trong 97,6 giây. Cả sáu nhân vật và ba chế độ vẽ đã qua 284.160 lần cập nhật với thao tác rê, nhấn, kéo, thả, cuộn và ngủ. Sau khi thu gom rác, Go giữ 1.211.648 byte ở giờ đầu và 1.211.552 byte mỗi giờ từ giờ thứ hai đến thứ tám. Không thấy xu hướng tăng trong phép đo này. Chưa chạy ứng dụng suốt tám giờ thật. Bài thử không mở cửa sổ, truy cập con trỏ, phát âm thanh hoặc đo bộ nhớ của lớp tích hợp hệ điều hành.

## 01/01/2027 · Đối chứng lượt tinh chỉnh bộ vẽ và nhịp thức

Các số dưới đây so với bản nguồn đã có bốn chế độ, trước khi thu hẹp vùng tô từng hàng và dùng tốc độ quay để ưu tiên tư thế. Cấu hình đo AppKit và Xvfb như mục bên dưới. Dữ liệu ngắn hạn, chưa xác nhận trên tất cả thiết bị.

### Bộ vẽ

So toàn bộ byte BGRA ở 64, 96, 144, 192 và 368 px. Với mỗi cỡ, dựng sáu nhân vật, 20 mục trong `Actions` tại các pha 0,16, 0,59 và 0,81. Cả 1.800 ảnh trùng khớp. Kiểm tra này dùng tư thế cố định, không so thời điểm đổi tư thế. `TestEllipsoidScanlines` kiểm tra việc cắt vùng tô với phép tính độc lập trên toàn khung.

```sh
go test -p 1 -cpu 1 -run '^$' -bench '^BenchmarkCursor$' -benchtime=120x -count=5 -benchmem ./internal/animation
```

Trung vị của năm lượt trên M1 Pro, không cấp phát heap trong đoạn đo.

| Cỡ (px) | Trung bình cũ → mới (ms) | p95 cũ → mới (ms) |
| --- | ---: | ---: |
| 96 | 0,834 → 0,767 | 1,333 → 1,293 |
| 144 | 0,860 → 0,790 | 1,371 → 1,301 |
| 192 | 0,464 → 0,431 | 0,711 → 0,681 |
| 368 | 1,603 → 1,472 | 2,401 → 2,309 |

Đầu vào cố định 120 Hz trong `BenchmarkPacedMotion` cho 120, 60 và 30 tư thế/giây ở Smooth, Balanced và Battery saver. Vẫn trả 120 vị trí/giây ở cả ba chế độ. Qua hai lượt 600 mẫu mỗi chế độ, p95 xử lý dưới 0,40 ms. Các số này loại chi phí điều phối và cửa sổ.

### AppKit trên M1 Pro cắm điện

Bốn lượt Balanced theo thứ tự cũ, mới, mới, cũ. Mỗi lượt đo 9 giây rê sau một giây khởi động. Đầu vào tổng hợp, cửa sổ trong suốt, không tiếng, không thay con trỏ. CPU tính theo một lõi. Khoảng gửi lấy mốc sau lệnh cập nhật lớp ảnh trong bản đo riêng.

| Bản | CPU | Vị trí/s | Tư thế/s | Khoảng gửi p95 / p99 (ms) |
| --- | ---: | ---: | ---: | ---: |
| Cũ | 18,91% | 115,8 | 64,87 | 15,98 / 20,48 |
| Mới | 17,19% | 116,1 | 60,01 | 14,76 / 21,44 |
| Mới | 16,57% | 117,2 | 60,00 | 14,16 / 19,26 |
| Cũ | 17,97% | 114,4 | 63,97 | 15,62 / 21,47 |

Một lượt Battery saver dùng 12,14% khi rê, 0,84% khi ngủ và 0,11% khi tạm ẩn. Khi rê có 116,1 vị trí/s, 30,01 tư thế/s và p95 khoảng gửi 15,03 ms. Footprint trong cả năm lượt rê là 12,2–12,5 MiB, RSS khoảng 69 MiB. Các bản đo này dùng dấu thời gian bên ngoài trước khi thêm chỉ số Active gap vào giao diện. Chưa đạt dưới 10% khi rê hay p95 khoảng gửi 8,33 ms. Cần đo thời gian hiển thị vật lý và tiêu thụ pin riêng.

Sau khi thêm Live performance, dùng hai lượt 3 giây riêng, cùng một màn hình với giới hạn yêu cầu từ AppKit lần lượt là 120 và 60 Hz. Đối chiếu số liệu ứng dụng với mốc ghi độc lập ngay sau lệnh cập nhật CALayer, trước khi trả về Go. Cả hai đều đo đường gửi trong tiến trình. Đây là phép kiểm bộ đo, chưa phải thử nghiệm hai màn hình vật lý.

| Giới hạn yêu cầu | Số khoảng | Live performance p95 / p99 (ms) | Mốc AppKit p95 / p99 (ms) |
| --- | ---: | ---: | ---: |
| 120 Hz | 352 | 13,57 / 19,29 | 13,33 / 19,29 |
| 60 Hz | 179 | 27,12 / 32,02 | 27,12 / 32,02 |

### X11 trên Ubuntu 24.04 ARM64 ảo

Auto dùng Smooth. Hai lượt mỗi bản theo thứ tự mới, cũ, cũ, mới. CPU khi rê từ 25,77–26,91% xuống 21,67–22,95%, khi ngủ từ 5,23–5,93% xuống 3,40–3,51%. Số lần tiến trình được lập lịch khi ngủ giảm từ 640–741 xuống 161–179 mỗi giây. RSS khi rê tăng từ 11,55 lên 12,62 MiB. Khi tạm ẩn, CPU bản mới dao động 0,14–0,44%. Một lượt Battery saver dùng 15,59% khi rê. Chưa đủ bằng chứng để kết luận về máy thật.

Kiểm tra bằng `MIU_TEST_FILES=1 bash tests/x11.sh` với đường dẫn tệp thực thi làm đối số. Ở mốc này, bài thử gồm ngủ 7,5 giây, rê một lần và kiểm tra cửa sổ dịch chuyển sau khoảng 140 ms. Đây là giới hạn phát hiện lỗi, không phải độ trễ điển hình. Đã gửi bốn âm qua stdin đến aplay thật với đầu ra ALSA null. Chưa kiểm tiếng qua loa.

## 01/01/2027 · Hiệu năng và tập trung trong bản nguồn

### Nhịp mô phỏng cố định

Chạy trên M1 Pro với một luồng Go. Cùng quỹ đạo elip, Bobtail 96 điểm ở tỉ lệ 2×, không bật âm thanh. Mỗi lượt khởi động một giây mô phỏng trước khi tính 600 mẫu, đo hai lượt. Mỗi mẫu phải trả một vị trí. p95 và p99 chỉ tính xử lý mô phỏng và ảnh trong Go. Các giá trị dưới đây lấy lượt có p95 cao hơn ở từng chế độ tại 120 Hz.

```sh
go test -p 1 -cpu 1 -run '^$' -bench '^BenchmarkPacedMotion$' -benchtime=600x -count=2 -benchmem ./cmd/miustep
```

| Chế độ | Tư thế mới/s | Xử lý trung bình (ms) | p95 (ms) | p99 (ms) |
| --- | ---: | ---: | ---: | ---: |
| Smooth | 120,0 | 0,452 | 0,508 | 0,518 |
| Balanced | 65,4 | 0,256 | 0,525 | 0,545 |
| Battery saver | 38,4 | 0,149 | 0,513 | 0,551 |

Sau khởi động, cả ba chế độ ở 60 và 120 Hz đều cho 0 B cấp phát heap mỗi mẫu trong phép đo này. Đổi hướng được ưu tiên nên số tư thế có thể vượt mức khi rê đều. Dùng `TestContactAtEveryDeadline` để so từng khung nhận bấm và cuộn của cả sáu nhân vật với ảnh dựng mới ở cùng thời điểm.

### Đường hiển thị AppKit

M1 Pro cắm sạc, cùng cỡ và quỹ đạo, cửa sổ trong suốt để tránh chiếm màn hình. Kiểm biên và căn từng vị trí lớp ảnh. Không bật thay con trỏ, không chạy menu, phím tắt hoặc máy chủ thiết lập. So một lượt bản trước khi tách nhịp với một lượt mỗi chế độ trong bản cuối. Mỗi đoạn rê dài 9 giây, sau 1 giây khởi động. CPU tính theo một lõi. Công suất là ước lượng của hệ thống cho tiến trình, chưa đo điện toàn máy hay thời lượng pin.

| Khi rê | CPU | mW | Vị trí/s | Tư thế/s | p95 gửi (ms) | p95 xử lý và gửi (ms) |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Đối chứng | 26,89% | 88,09 | 117,5 | 117,6 | 14,36 | 5,33 |
| Balanced | 16,72% | 70,31 | 113,8 | 63,8 | 16,60 | 5,63 |
| Battery saver | 14,58% | 35,20 | 117,2 | 37,3 | 14,36 | 4,85 |

Khoảng gửi p99 của Balanced và Battery saver là 23,69 và 19,88 ms. Xử lý p99 tương ứng 11,79 và 7,67 ms. Khoảng giữa hai lần gửi gồm cả chờ nhịp AppKit. Chưa đo thời điểm điểm ảnh xuất hiện trên màn hình. Chưa đạt mục tiêu CPU dưới 10% khi rê hay p95 khoảng khung trong 8,33 ms ở 120 Hz. Auto khi cắm điện dùng Smooth, không áp dụng mức tiết kiệm trong bảng.

Khi ngủ, hạ từ 6 xuống 4 tư thế/giây khi có bộ đánh thức bằng di chuyển. CPU đối chứng 1,19%, Balanced 0,88%. Khi tạm ẩn, Balanced dùng 0,07% và dừng gửi ảnh. Khi rê, footprint của Balanced là 12,28 MiB, RSS là 65,91 MiB. RSS gồm cả trang chia sẻ. Cửa sổ thiết lập và các tiến trình trình duyệt cần đo riêng.

Lượt Balanced bật cả âm tương tác và âm di chuyển, đặt riêng âm lượng AVAudioPlayer bằng 0 trong bản đo. Khi rê, CPU là 19,64%, footprint 15,20 MiB, p95 khoảng gửi 17,89 ms. Thử riêng 12 lần phát PCM im lặng gồm phát hết, hủy trước khi phát và hủy sau khi bắt đầu. Đã thử từ chối dữ liệu lỗi. Phép thử không đánh giá bằng tai hoặc đo độ trễ ra loa.

### Ubuntu 24.04 ARM64, Xvfb và xcompmgr

Máy ảo giới hạn 0,85 lõi và 384 MiB. Lượt cuối chạy theo thứ tự Battery saver, Auto không báo pin và Battery saver. Đo CPU tiến trình từ thời gian được lập lịch, RSS từ statm. Mỗi lượt rê 3 giây, ngủ 2 giây và tạm ẩn 2 giây. Số đo ngắn chịu ảnh hưởng của bộ lập lịch máy ảo.

| Chế độ | Rê | Ngủ | Tạm ẩn | p95 khoảng gửi khi hoạt động | p95 xử lý |
| --- | ---: | ---: | ---: | ---: | ---: |
| Battery saver, lượt 1 | 15,16% | 5,58% | 0,18% | 25,31 ms | 6,65 ms |
| Auto, dùng Smooth | 26,89% | 5,47% | 0,15% | 25,07 ms | 8,37 ms |
| Battery saver, lượt 2 | 14,63% | 4,63% | 0,25% | 24,66 ms | 6,73 ms |

RSS khi rê khoảng 12,6 MiB. Hai lượt đối chứng trước đó dùng 23,78–24,06% khi rê và 0,65–0,79% khi tạm ẩn. Chưa thấy cải thiện CPU khi rê ở Auto trên X11. Chưa đạt p95 khoảng khung 16,67 ms hay CPU dưới 1% khi ngủ ở môi trường này.

Dùng Xvfb riêng để thử các nút và cuộn giữa hai lần vẽ, kiểm tra thuộc tính tên lớp và toàn màn hình, hẹn ẩn khi đang thay con trỏ, tâm dấu chân khi đổi cỡ, kéo tệp, chọn chữ, đổi cỡ vùng, tiến trình chính treo, thoát bất thường và mất compositor. Kiểm đường truyền WAV đến stdin bằng trình nhận thử. Chưa kiểm loa Linux. GNOME và KDE Wayland chỉ kiểm việc từ chối khởi động lớp X11.

### Chức năng và giới hạn

Bản thử Universal ký ad hoc chiếm khoảng 16 MiB trên đĩa. Kích thước mã thực thi theo kiến trúc lần lượt là 7,28 MiB trên Mac ARM64 và 8,02 MiB trên Mac Intel. Tệp Windows x64 8,12 MiB, ARM64 7,33 MiB và x86 8,02 MiB. Đây là số đo tệp trước khi tạo bộ cài.

- Trình duyệt Chrome không giao diện dùng hồ sơ tạm và máy chủ thiết lập thật. Kiểm tra bốn chế độ, lưu cấu hình, hẹn giờ và tiếp tục, âm lượng nhóm, số liệu khi mở bảng, đủ 18 nút động tác, đổi ngôn ngữ và khôi phục mặc định. Mô phỏng 20 vòng ẩn và hiện khi đang xem một khung xương. Rút ngắn bộ hẹn giờ giải phóng ảnh trong kiểm thử. Chưa đo riêng bộ nhớ WebKit qua 20 lần thay pet.
- AppKit dùng đầu vào tổng hợp. Kiểm tâm dấu ở ba kiểu và hai cỡ, ẩn, hiện, thức dậy và nhịp dự phòng. Không yêu cầu ẩn con trỏ thật của máy đang làm việc. Cần kiểm lại trên cả pin và nguồn điện, màn hình 60/120 Hz, nhiều màn hình và Mac Intel.
- Windows x64, ARM64, x86 đã chạy vet và biên dịch chéo. Kiểm dữ liệu mẫu Raw Input 64 bit trên máy phát triển. Chưa chạy Windows 10/11, chưa xác nhận chuột 1.000 Hz, touchpad, chuyển DPI, toàn màn hình và khôi phục sau khi Explorer khởi động lại. Tiếp tục để mũi tên hệ thống hiện trên Windows.
- Khi kiểm trên máy đích, so các chế độ với cùng pet, cỡ ảnh, màn hình và đường rê. Chạy hai lượt tắt và bật tiếng. Ghi CPU, RSS, p95 và p99 bằng `-duration` kết hợp công cụ của hệ điều hành. Tách trường hợp có và không có cửa sổ thiết lập. Kiểm đường thoát trước khi thử thay con trỏ. Chạy thêm phiên 8 giờ để đánh giá rò rỉ. Các phép đo ngắn chưa đủ cho kết luận dùng cả ngày.

## 01/01/2027 · Bộ vẽ và ảnh xem trước

Đối chứng là phiên bản cục bộ sau lần giảm số khung tĩnh trùng nhau. Cả hai dùng cùng chất lượng khử răng cưa, độ phân giải và số khung. [Cách đo lại](../CONTRIBUTING.md#measure-a-performance-change).

### Bộ nhớ và thời gian tạo PNG

Trên M1 Pro, mỗi tiến trình thử tạo một ảnh Bobtail với bộ đệm mới, ghi vào bộ đếm byte. Ba lượt xen kẽ cho mỗi phiên bản, lấy trung vị. Đo thời gian từ lúc bắt đầu dựng tới khi ghi xong PNG. Bộ nhớ đỉnh là peak memory footprint của tiến trình thử do `/usr/bin/time -l` báo. Không gồm máy chủ HTTP, WebView hay lớp con trỏ.

| Ảnh | Trước (ms) | Sau (ms) | Đỉnh trước (MiB) | Đỉnh sau (MiB) |
| --- | ---: | ---: | ---: | ---: |
| Chân dung 960 px | 32,8 | 18,4 | 26,4 | 20,3 |
| Đi bộ, 60 khung | 317 | 171 | 42,0 | 12,6 |
| Đứng yên, 120 khung | 435 | 238 | 54,1 | 11,0 |
| Rê và kéo, 240 khung | 617 | 325 | 67,0 | 10,5 |

Với 240 khung, vùng ảnh NRGBA phía máy chủ giảm từ 60 xuống 4 MiB, tổng cấp phát từ 63,2 xuống 7,1 MiB. Trình duyệt vẫn cần giải mã đủ 4.096 × 3.840 điểm ảnh. Dùng bộ lọc PNG cố định làm kích thước tệp thay đổi theo cảnh. Chân dung tăng từ 116.924 lên 124.875 byte, ảnh 240 khung giảm từ 4.649.225 xuống 4.346.366 byte. So sánh sau giải mã khớp từng byte ở sáu trường hợp gồm ảnh nhỏ, chân dung, đi bộ, lăn có xương, đứng yên và rê kéo.

Trên Ubuntu ARM64 ảo giới hạn 0,85 lõi và 384 MiB, trung bình hai lượt mỗi bản cho 240 khung là 809 xuống 458 ms. RSS đỉnh từ 69,4 xuống 13,3 MiB theo GNU time. Chỉ so sánh trước và sau trong cùng hệ điều hành vì RSS và footprint có cách tính khác nhau.

### Chi phí vẽ con trỏ

Trên M1 Pro, mỗi lượt gồm 120 khung mỗi cỡ, sáu nhân vật, một luồng Go, năm lượt xen kẽ mỗi bản. Bảng ghi trung vị của thời gian trung bình từng lượt và trung vị của p95 từng lượt. Không có cấp phát heap mỗi khung sau khi làm nóng. So 1.800 khung BGRA ở năm kích thước cho kết quả khớp từng byte.

| Cỡ | Trước (ms) | Sau (ms) | p95 trước (ms) | p95 sau (ms) |
| --- | ---: | ---: | ---: | ---: |
| 96 px | 0,886 | 0,858 | 1,351 | 1,377 |
| 144 px | 0,923 | 0,875 | 1,411 | 1,412 |
| 192 px | 0,513 | 0,476 | 0,760 | 0,723 |
| 368 px | 1,793 | 1,637 | 2,570 | 2,511 |

Trung bình mỗi lượt giảm khoảng 3–9%. P95 ở 96 và 144 px chưa cải thiện. Đo riêng bộ vẽ không đủ để kết luận về độ trễ từ lúc bấm đến khi màn hình hiển thị.

### Đối chiếu khi đang chạy

M1 Pro cắm sạc, Bobtail 96 điểm, âm thanh tắt, giữ mũi tên hệ thống. Dùng bộ đo AppKit ẩn và đầu vào mô phỏng mô tả ở mục macOS bên dưới. Ba lượt mỗi bản theo thứ tự cũ, mới, mới, cũ, cũ, mới. Lấy trung vị trong 9 giây rê và 4,5 giây đứng yên mỗi lượt.

| Trạng thái | CPU một lõi | Công suất tiến trình (mW) | Khung gửi/giây | Khoảng khung p95 (ms) | Xử lý p95 (ms) |
| --- | ---: | ---: | ---: | ---: | ---: |
| Rê, cũ | 27,89% | 96,95 | 116,9 | 14,47 | 6,13 |
| Rê, mới | 28,92% | 81,63 | 116,7 | 15,36 | 6,66 |
| Đứng yên, cũ | 6,33% | 16,13 | 23,8 | 50,33 | 7,59 |
| Đứng yên, mới | 6,97% | 12,97 | 23,8 | 51,64 | 10,38 |

CPU lúc rê dao động 25,97–28,93% ở bản cũ và 28,66–28,94% ở bản mới. Footprint trung vị khi rê là 12,53 và 12,24 MiB. Số đo công suất do hệ thống ước tính giảm, nhưng CPU và khoảng khung p95 tăng. Chưa thể kết luận tiết kiệm pin, giảm CPU khi chạy nền hay đạt đều 120 Hz. Cần tách chi phí chờ lịch hệ thống, gọi AppKit và hiển thị thật trước khi thay đổi tần số cập nhật.

Ubuntu 24.04 ARM64 trong Xvfb, cùng giới hạn trên, hai lượt mỗi bản theo thứ tự mới, cũ, cũ, mới. Khi di chuyển, p95 xử lý khung giảm từ 7,76–8,32 xuống 7,00–7,68 ms. Khoảng cách khung p95 vẫn dao động từ 24,19 tới 32,68 ms so với 25,25–25,99 ms trước đó. CPU khi di chuyển từ 19,6–21,1% sang 18,7–24,6% một lõi, RSS từ 11,57 lên 12,57 MiB. Chưa có bằng chứng giảm CPU toàn ứng dụng trên X11 hay đạt 60 Hz ổn định trong máy ảo. Đã qua kiểm tra bấm và cuộn giữa hai khung, kéo tệp, chọn chữ, đổi cỡ vùng làm việc, điểm bấm, tạm ẩn và phục hồi khi treo.

Chrome headless đã qua thử thay pet nhanh, xoay, xem từng khung, đổi hướng, phát lại và kiểm luồng phục hồi mô phỏng. Bài thử dùng máy chủ thiết lập riêng, không đăng ký phím tắt hay lấy đầu vào của desktop. Trên Windows x86, x64 và ARM64 đã chạy `go vet` và biên dịch chéo ứng dụng cùng hai tệp kiểm thử. Chưa có số đo trên Windows 10, Windows 11 hay Mac Intel.

Lần đo tiếp theo cần tách chi phí giải mã và giữ ảnh ở WebView khỏi bộ nhớ máy chủ. Khi đo desktop, so p95 lấy mẫu và gửi khung với ngân sách 16,67 ms ở 60 Hz và 8,33 ms ở 120 Hz. Ghi riêng số khung trễ, lần mất bấm hoặc cuộn, tình trạng khôi phục con trỏ, bộ nhớ sau nhiều lần mở đóng thiết lập và điện năng khi bật tiếng. Các máy chạy workflow thủ công chỉ đo phần dựng hình và mã hóa ảnh.

## Đo hiệu năng đa nền tảng sau đợt tối ưu Mac

Ngày 01/01/2027. Đối chứng là mã đã tối ưu vòng lặp Mac ở mục bên dưới. Xem [cách đo lại](../CONTRIBUTING.md#measure-a-performance-change). Chạy `BenchmarkCursor` với 120 khung cho mỗi cỡ, gồm sáu nhân vật. Sau khi làm nóng bộ đệm, bốn cỡ đều ghi nhận 0 lần cấp phát heap mỗi khung. Bảng chỉ tính phần dựng ảnh.

| Cạnh ảnh | M1 Pro macOS, p95 trung vị 5 lượt | Ubuntu ARM64 ảo, p95 một lượt |
| --- | ---: | ---: |
| 96 px | 1,39 ms | 1,54 ms |
| 144 px | 1,42 ms | 1,49 ms |
| 192 px | 0,77 ms | 0,82 ms |
| 368 px | 2,60 ms | 2,96 ms |

Ảnh nhỏ dùng nhiều mẫu trên mỗi điểm ảnh để giữ nét. Một thử nghiệm đổi cách trộn mẫu cho ảnh giống hệt trên 1.800 khung, nhưng chỉ giảm 0,3–1,9% thời gian trung vị trên Mac. Đã bỏ thử nghiệm vì chênh lệch nhỏ so với dao động giữa các lượt.

### Mac và Windows

Trên M1 Pro, đo riêng một lượt mỗi bản ở chế độ giảm chuyển động. Dùng cùng bộ đo AppKit mô tả bên dưới, giữ yên con trỏ rồi cho chạy lại. Ở giây 1,8–6,2, CPU giảm từ 1,70% xuống 0,51% một lõi. Ở giây 7–10, CPU giảm từ 0,48% xuống 0,16%. Khi đã đứng yên, ứng dụng vẫn nhận mẫu đầu vào nhưng không gửi lại ảnh tĩnh. Trong 1,7 giây chuyển động tiếp theo, CPU tăng từ 8,56% lên 9,88%, tốc độ tăng từ 112 lên 117 khung/giây. Mẫu ngắn này chưa cho thấy cải thiện CPU khi di chuyển. Không áp dụng các số này cho chế độ hoạt ảnh thông thường.

Windows đã qua `go vet`, biên dịch chương trình và tệp kiểm thử cho x86, x64 và ARM64. Đã đưa các biến tạm dùng với Win32 ra ngoài vòng lặp và hàm nhận gói chuột. Cần đo trên Windows 10 và 11, bao gồm chuột tần số cao, touchpad, thời gian hiện lại từ khay và màn hình khác DPI. Chưa có dữ liệu CPU hoặc pin Windows.

### Linux X11

Ubuntu 24.04 ARM64, Xvfb 1024 × 768, xcompmgr, giới hạn 0,85 lõi và 384 MiB cho cả môi trường. Bobtail 96 px, tắt tiếng, giữ mũi tên gốc. Chạy theo thứ tự mới, cũ, cũ, mới. Lấy trung bình hai lượt mỗi bản. CPU là tổng thời gian chạy các luồng MiuStep từ `/proc/<pid>/task/<tid>/schedstat` chia thời gian thực. Mỗi khoảng đứng yên và di chuyển dài 3 giây, các khoảng khác dài 2 giây.

| Trạng thái | CPU một lõi trước | CPU một lõi sau |
| --- | ---: | ---: |
| Di chuyển | 24,03% | 23,53% |
| Đứng yên | 12,22% | 11,00% |
| Ngủ | 6,30% | 5,58% |
| Giảm chuyển động, đứng yên | 5,77% | 4,68% |
| Tạm ẩn | 5,09% | 0,79% |

Mức giảm rõ nhất ở trạng thái tạm ẩn. CPU khi giảm chuyển động dao động từ 2,96 đến 6,40% ở bản mới. RSS khi di chuyển tăng từ 11,62 lên 12,57 MiB. Khoảng khung p95 khi hoạt động là 22,91 và 24,02 ms, còn vượt 16,67 ms của màn hình 60 Hz. Cần đo trên desktop Linux thật trước khi kết luận về độ mượt hoặc pin. Thử riêng chế độ thay con trỏ với nhấn, kéo tệp, chọn chữ, đổi kích thước, tạm dừng, treo, thoát bất thường và mất compositor.

## macOS · Đo cục bộ sau 0.13.0

Ngày 01/01/2027. MacBook Pro M1 Pro, macOS 27.2.1, nguồn AC, Go arm64 với một luồng thực thi Go. So mã trong gói nguồn 0.13.0 với bản sửa cục bộ. Mỗi bản chạy ba lượt riêng, lấy trung vị của từng chỉ số. Các ứng dụng khác vẫn chạy. Không dùng các mẫu quan sát tự do của người dùng làm số liệu đối chứng.

Bộ đo chạy vòng lặp AppKit, lấy nhịp màn hình thật và cập nhật lớp ảnh trong panel trong suốt. Dùng hồ sơ tạm, Bobtail 96 điểm, âm thanh tắt, mũi tên hệ thống. Tắt menu, phím tắt, máy chủ thiết lập và theo dõi sự kiện thật trong bản đo. Đưa tọa độ vào ngay trước bước chọn màn hình, không điều khiển chuột. Trong 10 giây đầu, x = 450 + 190 cos(3,4t), y = 400 + 170 sin(3,4t) với t tính bằng giây. Giữ điểm cuối, ẩn ở giây 27 và cho chạy lại ở giây 34. Lấy mẫu ở giây 1–10, 11,5–16, 18–27, 28–34 và 35–37.

| Trạng thái | CPU % | Đánh thức/s | mW | Footprint MiB | RSS MiB | Khung/s | p95 cách khung ms | p95 xử lý ms |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Di chuyển · cũ | 26,64 | 2703 | 381,06 | 13,19 | 68,0 | 111,4 | 17,52 | 8,72 |
| Di chuyển · mới | 19,58 | 2782 | 174,94 | 12,58 | 69,7 | 116,7 | 14,44 | 5,12 |
| Đứng yên · cũ | 7,27 | 804 | 58,58 | 13,02 | 68,0 | 21,3 | 58,59 | 12,98 |
| Đứng yên · mới | 4,55 | 558 | 28,24 | 12,50 | 69,6 | 23,6 | 52,05 | 6,86 |
| Ngủ · cũ | 3,59 | 501 | 21,27 | 12,92 | 65,6 | 5,7 | 180,30 | 8,33 |
| Ngủ · mới | 1,12 | 130 | 7,09 | 12,56 | 65,7 | 5,9 | 175,47 | 9,09 |
| Tạm ẩn · cũ | 2,35 | 362 | 8,30 | 13,09 | 66,4 | 0,0 | — | — |
| Tạm ẩn · mới | 0,08 | 11 | 0,19 | 12,69 | 66,1 | 0,0 | — | — |
| Hiện lại · cũ | 27,75 | 2912 | 373,20 | 13,28 | 66,8 | 113,5 | 16,15 | 8,53 |
| Hiện lại · mới | 22,72 | 2568 | 143,19 | 12,84 | 66,5 | 117,9 | 15,01 | 5,38 |

CPU là tổng thời gian người dùng và hệ thống từ `getrusage` chia cho thời gian thực, 100% tương ứng một lõi. Dùng `proc_pid_rusage` v6 để lấy chênh lệch `ri_interrupt_wkups` và `ri_energy_nj` mỗi khoảng. mW là công suất trung bình hệ điều hành quy cho tiến trình. Footprint và RSS là ảnh chụp cuối khoảng. Khoảng khung tính giữa hai lần giao ảnh. Thời gian xử lý tính từ mẫu đầu vào đến sau khi giao ảnh cho Core Animation, chưa tính chờ lấy mẫu và độ trễ màn hình.

Khi di chuyển, CPU từng lượt dao động từ 20,4 đến 29,5% ở bản cũ và từ 17,5 đến 28,2% ở bản mới. Khoảng này chồng lấn. Số lần đánh thức khi di chuyển và RSS tăng nhẹ, dù thời gian xử lý khung giảm. Khi ngủ, p95 xử lý tăng từ 8,33 lên 9,09 ms. Tách riêng các trường hợp đó khi đo lại trên máy chạy pin.

So ảnh BGRA của 6 nhân vật × 20 động tác × 3 thời điểm × 5 kích thước (64, 96, 144, 192, 368 px) cho cùng kết quả ở cả 1.800 khung. Kiểm cả tọa độ lớp ảnh cộng vị trí cửa sổ so với vị trí đích. Thử trong AppKit với tín hiệu tổng hợp để đánh thức bằng một cú bấm, tạm ẩn và hiện lại, đổi chế độ nguồn và ngắt nhịp màn hình. Kiểm riêng việc đóng đường ống bảo vệ khi mất dấu bấm hoặc quá hạn bằng đối tượng giả.

Các số trên chưa đo chế độ thay con trỏ, phát âm qua loa, chi phí WindowServer khi hiển thị thật hay thời lượng pin. Cần kiểm tra nhấn và cuộn sau khi ngủ với thiết bị thật, rút cắm màn hình khác tỉ lệ, mất tiến trình bảo vệ, chạy pin dài hạn, Mac Intel và Ventura. Bộ vẽ dùng chung cũng cần chạy lại trên Windows và X11 trước khi phát hành.

## 0.13.0 · Bản thử công khai

- Kiểm tra khớp chân của Bobtail và Shorthair ở tốc độ 110, 820 và 1300 điểm/giây. Đo độ nhấc chân và bật lại khi bấm trái, phải và giữa ở màn hình xem trước và với đầu vào mô phỏng trên desktop.
- Trên Mac Apple Silicon, chạy thử DMG Universal trong 15 giây. Trong 822 mẫu khi hoạt động, thời gian vẽ ở phân vị 95 là 2,98 ms. Chưa đo pin hay độ trễ đầu vào trong phiên dài.
- Kiểm tra giao diện bằng Chrome headless và hồ sơ tạm. Kiểm chữ ký, tệp sai nội dung, hủy tải, phục hồi khi khởi động lỗi bằng mô phỏng. Đã thử tải sáu bộ cài qua nguồn cập nhật giả lập. Cần bản ký tiếp theo để kiểm nâng cấp thực tế từ 0.13.0.
- Ubuntu 24.04 X11 với Xvfb trên ARM64 và x64 giả lập đã qua thử kéo tệp, chọn chữ và khôi phục con trỏ. Trên ARM64, nâng cấp thủ công từ 0.12.3 rồi quay về bản cũ giữ nguyên tệp thiết lập. Windows mới được biên dịch và kiểm tra nội dung bộ cài. Xem [các bước còn cần thử trên thiết bị thật](release.md).

## 0.12.3 · Bản thử công khai

Ngày 31/12/2026. [Ma trận kiểm thử](release.md) liệt kê phần cần kiểm trên thiết bị thật.

- `TestDesktopContact` kiểm điểm chạm sau cú nhấn kéo dài một khung. Có 7 vị trí, 3 nút, 4 cỡ và 2 tần số mô phỏng 60/120 Hz. Ở 96 px và 60 Hz, bài thử tắt hiệu ứng rồi kiểm thêm độ đục của ảnh tại điểm chạm.
- Windows 10 và 11 có bộ thử sự kiện đầu vào. Đã chạy phần mô phỏng trên Mac. Kiểm ba nút ở cả tọa độ âm, gốc và góc màn hình, chạm đúp rồi kéo và thả ở tỉ lệ 100%, 125%, 150%, 200%. Bài thử phát hiện tranh chấp dữ liệu chạy 10 lượt cho nhóm Touchpad. Có thêm [bài thử touchpad tự chọn](release.md#windows-touchpad-checks) chỉ chạy khi bật biến môi trường trên máy Windows. Phần dùng API Windows mới được biên dịch cho x86, x64 và ARM64. Chưa xác nhận touchpad vật lý. Đã mở bản riêng trên Mac Apple Silicon. Kiểm tra cả hai kiến trúc trong DMG cho thấy mức tối thiểu macOS 13. Chưa chạy trên Intel hoặc macOS 13.
- Trên Mac, chạy cửa sổ thiết lập qua Chrome với hồ sơ tạm. Dùng Tab, Enter và Escape trong chế độ tối, tăng tương phản, giảm chuyển động và cửa sổ 360 × 420. Kiểm thêm giảm độ trong suốt, màu bắt buộc và chỉ báo tiêu điểm. Mô phỏng phản hồi bật trễ và trạng thái cũ để tránh ẩn con trỏ của máy đang dùng. Kiểm trực tiếp API với yêu cầu khôi phục lặp, khóa phiên sai và phím tắt không khả dụng. Chưa xác nhận bằng trình đọc màn hình.
- Trên Xvfb, một lần nhấn và nhả trước lần lấy mẫu kế tiếp bị bỏ lỡ ở mã X11 cũ. Với XInput2, bộ thử nhận đủ các nút 1–7 và mẫu tiếp theo không lặp lại. Tái kiểm bằng `MIU_TEST_FILES=1 tests/x11.sh` theo [hướng dẫn đóng góp](../CONTRIBUTING.md).
- Ubuntu 24.04 ARM64, Xvfb 1024 × 768, xcompmgr. Cài mới DEB, nâng cấp từ 0.12.2, gỡ và kiểm từ chối Wayland. Trên cùng máy ảo, chạy thêm tệp x64 trích từ DEB qua mô phỏng. Kiểm vị trí tâm dấu tròn và dấu chân, sự kiện đến cửa sổ bên dưới, chuyển tệp GTK, chọn nguyên văn bản và đổi kích thước hai ngăn. Kiểm tiến trình giữ yêu cầu ẩn đã thoát khi tạm dừng, treo, mất tiến trình chính hoặc mất compositor. Cần quan sát mũi tên trên màn hình thật.

### Hiệu năng X11 ảo

Giới hạn môi trường ở 0,85 lõi và 256 MiB, Go 1.22.2 ARM64 với một luồng thực thi Go. Dùng 120 lần di chuyển tổng hợp trên Xvfb. Đo từ khi gửi tọa độ đến lúc máy chủ X báo tâm cửa sổ dấu tròn trùng tọa độ đích. Chưa tính thời gian phần cứng và hiển thị vật lý.

| Thời điểm gửi vị trí dấu | Trung vị | p95 | Lớn nhất |
| --- | ---: | ---: | ---: |
| Sau khi vẽ thú cưng | 8,88 ms | 21,86 ms | 41,15 ms |
| Trước khi vẽ thú cưng | 9,18 ms | 19,09 ms | 36,35 ms |

Mỗi thứ tự đo một lượt. Chưa đủ dữ liệu để khẳng định mức cải thiện trên máy thật. Khi giữ mũi tên gốc và đóng thiết lập, tiến trình ứng dụng dùng 10% một lõi và RSS đỉnh 11.408 KiB trong 10 giây đứng yên tính cả khởi động. Khi chạy theo vòng tròn trong 8 giây, ứng dụng vẽ 471 khung, dùng 21% một lõi, RSS đỉnh 11.436 KiB. p95 thời gian dựng là 8,07 ms và p95 khoảng cập nhật là 24,15 ms. Vẫn còn khung vượt ngân sách 16,67 ms ở 60 Hz.

## 0.12.2 · Tự đánh giá

Ngày 31/12/2026. Kết quả kiểm tra tại máy phát triển trước khi phát hành bản thử. Cần kiểm trên máy thật trước khi coi chế độ thay mũi tên đủ an toàn cho công việc hằng ngày.

| Góc nhìn | Đã kiểm | Giới hạn |
| --- | --- | --- |
| Người dùng mới | Màn hình chính có bật tắt, đường vào thiết lập, phím tắt, nút thoát và sáu động tác. Bảng chọn thú ở bên phải. | Cần thử với người mới để biết có tự tìm được cách khôi phục con trỏ hay không. |
| Dùng hằng ngày | Đổi sáu nhân vật, nhớ màu riêng, chỉnh độ bám, tắt phản ứng cuộn, lắc hoặc bấm. | Một pet tại một thời điểm. Chưa tự ẩn khi họp. |
| Hoạt ảnh | 6 nhân vật × (8 cảnh × 60 + 11 cảnh × 120 + 1 cảnh × 240 khung) ở cỡ 96, kiểm viền, alpha và chuyển động. Thêm 2.700 khung có thao tác chồng nhau ở cỡ 64. | Các tư thế dùng chung mô hình khớp chân. Đổi hướng nhanh còn có thể nhận ra bước chuyển góc nhìn. Chưa có đối chiếu từng khung với app tham khảo. |
| Thiết kế và trợ năng | Giao diện sáng, tối, mục chọn thú theo nhóm, dừng và tua thử. Bố cục 375 px, phím Escape. | WebKit trên Mac, trình duyệt trên hệ khác. Chưa kiểm đủ trình đọc màn hình, tương phản, giảm trong suốt hay sử dụng chỉ với bàn phím. |
| Riêng tư và phục hồi | Dữ liệu thiết lập trong hồ sơ riêng. Hình xem thử và tiếng sủa tạo trên máy. Bộ kiểm tra điểm bấm X11 dùng màn hình ảo. | Ẩn mũi tên chỉ thử trong phiên, Windows giữ con trỏ gốc. Không thay thế thử trực tiếp trên nhiều màn hình và ứng dụng. |
| Mở rộng | Golden có tệp riêng cho tai, bờm và mặt. Đuôi và dáng đi dùng chung bộ chiếu theo góc. Thử đọc cấu hình cũ có ba ô lưu màu. | Phải đồng bộ thứ tự menu, danh mục và UI khi thêm thú. Chưa nhập gói ngoài. |

## Phạm vi phát hành

[Ma trận và quy trình kiểm tra hiện hành](release.md) có mục riêng cho từng bản thử. Các phần theo số phiên bản bên dưới ghi nhận kết quả tại thời điểm đo. Không dùng số liệu từ bản cũ làm cam kết hiệu năng của bản mới.

## Kiểm tra bổ sung ở 0.12.2

- `TestAxeEdgeLeads` so lưỡi, gáy và hai đầu lưỡi theo 24 hướng. `TestWeaponContacts` kiểm hướng hiệu ứng và tắt hiệu ứng. Quan sát các pha nâng, hạ và chạm từ ba góc.
- `TestPetCallGesture` kiểm hai thao tác gọi cho năm thú, kể cả giữ nút. `TestSound` kiểm WAV và biên độ của toàn bộ danh mục. `TestCatSyllables` kiểm hai âm tiết và khoảng nghỉ. `TestPriorityAndMute` kiểm tiếng gọi được ưu tiên và xóa âm chờ khi tắt.
- Dùng `MIU_AUDIO=1 go test -p 1 -count=1 ./internal/audio -run TestMotionSample` để dựng lại tệp nghe thử. Không cần thu âm, chỉnh loa hoặc tải tệp bên ngoài.

## Kiểm tra bổ sung ở 0.12.1

- `TestWeaponContacts` thay cho `TestHammerContacts`, kiểm vị trí chạm và sét riêng của rìu, búa và cả hai. Trên Mac Apple Silicon, đã thử kéo trên đĩa trong cửa sổ WebKit. Góc đọc được sau một lần kéo là 87°.
- Trong hồ sơ tạm, thử đổi pet liên tiếp, bấm chuột phải, giữa rồi trái, chọn cả 18 nút động tác, đổi tám hướng, tua, xem khớp, âm thanh và khôi phục mặc định. Kiểm tra này dùng Chrome với tiến trình Mac. Chưa kiểm lại thay con trỏ trên desktop hoặc chạy bản vá trên Windows, Linux và Intel Mac.
- Đóng gói riêng cho Apple Silicon bỏ phần mã máy Intel. Bản Universal vẫn có cả hai kiến trúc. Nén DMG chỉ giảm dung lượng tệp tải. Đo riêng dung lượng ứng dụng bằng `du -sk /Applications/MiuStep.app`. Dữ liệu cài đặt của người dùng và bộ nhớ khi chạy là các phép đo riêng.

## Thay đổi và giới hạn của 0.12

- Ảnh trưng bày giữ nguyên 960 × 960 pixel sau khi đổi pet. Ở chế độ trưng bày, ảnh tĩnh dùng độ đục tối đa. Chọn Actual size để kiểm tra độ đục và cỡ thật. Kéo ngang để quay, ảnh nháp 640 px. Thả chuột để dựng lại độ phân giải cao. Chuyển động phát từ ảnh ghép 256–384 px mỗi ô, vẫn có thể mềm hơn ảnh tĩnh khi xem trên màn hình Retina.
- TestPortraitMemory so từng kênh màu sau khi đổi pet và xoay. TestPortraitCamera kiểm khớp mỗi 10°. TestPortraitConnected kiểm vùng liên thông mỗi 15°. Cả sáu nhân vật dùng chung phép chiếu. Bộ thử phát hiện khối tách rời, không đánh giá được hoàn toàn cảm giác tự nhiên.
- TestHammerContacts kiểm tia sét trái, phải, cả hai và trạng thái tắt. TestLiveCues mô phỏng hai tốc độ và ba nút bấm. Ở tốc độ thấp, chân trước và sau lệch pha, bàn chân gập theo bước. Khớp và lông vẫn được cách điệu.
- Trong All motions, bấm đủ tám hướng và tâm ở mục Move & drag. Hai mũi tên ngoài rìa và phím trái, phải điều khiển từng khung. Kiểm cả lúc dừng, phát tiếp, thay đổi tốc độ và xem khớp.
- Thử trên trình duyệt với ứng dụng Mac chạy trong hồ sơ tạm. Kiểm cả nút Preview sounds và mười âm riêng. Đo mẫu khác 0 trên Web Audio khi AudioContext đang chạy, kiểm thông báo âm lượng 0 và giữ trạng thái tắt âm tự động. Phép thử không kiểm tra loa vật lý hoặc chất lượng chủ quan.
- Đã nâng cấp hồ sơ Mac từ 0.11 lên 0.12. Toàn bộ 19 trường được giữ, thêm một ô màu trống cho Storm. Thay con trỏ vẫn tắt sau khi mở lại. Trên Ubuntu ARM64, nâng cấp DEB từ 0.11.0, kiểm tệp kéo qua GTK trên X11 ảo, phím khôi phục, tự phục hồi khi tạm ngưng tiến trình và gỡ gói. Chưa xác minh Windows, macOS Intel hoặc Linux amd64 trên phần cứng tương ứng.

### Đo hiệu năng 0.12

Kết quả dưới đây tính riêng tiến trình app. Không cộng WebKit, trình duyệt hoặc bộ phát âm thanh ngoài. Bộ đo không thu dữ liệu đường chuột của người dùng.

Trên Mac Apple Silicon, chạy riêng ứng dụng với một luồng Go, dùng hồ sơ tạm và gọi API ảnh lần lượt cho sáu nhân vật. `vmmap -summary` báo physical footprint từ 18,1 MiB đến đỉnh 46,6 MiB và còn 22,3 MiB sau sáu giây. RSS ở cuối lượt là 100,1 MiB. Đây là hai cách tính bộ nhớ khác nhau. Cùng kịch bản trước khi tách vùng nhớ dựng ảnh khỏi bộ vẽ con trỏ cho đỉnh 63,9 MiB và còn 55,8 MiB. Thời gian nhận PNG 960 px qua loopback trong lượt cuối là 87–152 ms.

Chạy app Mac cỡ mặc định, đóng thiết lập, 15,24 giây. Trong 850 khung có 657 khung hoạt động. Tiến trình dùng 1,64 giây CPU người dùng và 0,44 giây hệ thống, khoảng 13,6% một lõi trong lượt ngắn này. Đỉnh physical footprint 21,0 MiB và đỉnh RSS 82,3 MiB. p95 của khoảng cập nhật khi hoạt động là 12,33 ms, đường vẽ 2,65 ms. Số liệu có cả lúc khởi động và thoát, không đại diện cho pin cả ngày.

TestRenderProfile mô phỏng đầu vào 120 Hz, bỏ 120 mẫu khởi động và đo 960 lần cập nhật cùng vẽ, chưa gồm hiển thị qua hệ điều hành. Lượt dưới đây chạy khi máy đang ghi swap. Độ trễ đuôi tăng rõ ở Shiba. Không suy ra FPS thực hoặc mức sử dụng pin từ bảng này.

| Nhân vật, 368 px | Trung vị (ms) | p95 (ms) | p99 (ms) |
| --- | ---: | ---: | ---: |
| Golden | 2,97 | 4,39 | 6,74 |
| Bobtail | 2,13 | 4,60 | 8,07 |
| Thỏ | 1,67 | 3,56 | 7,19 |
| Shiba | 2,19 | 6,88 | 16,63 |
| Mèo lông ngắn | 1,90 | 2,41 | 3,60 |
| Storm | 2,24 | 3,53 | 5,48 |

Trên X11 ảo giới hạn một CPU, lượt 10 giây chủ yếu nghỉ dùng 11% CPU và RSS đỉnh 11.304 KiB. Lượt rê liên tục dùng 22% CPU, RSS đỉnh 11.316 KiB, p95 khoảng cách hai lần cập nhật 23,38 ms và p95 đường vẽ 6,69 ms. Không thể đảm bảo 60 Hz đều trong môi trường này.

Các mục từ 0.11 trở xuống ghi lại kết quả tại thời điểm kiểm thử từng bản. Một số điều khiển, độ phân giải và tệp đã đổi trong 0.12.

## Màn hình chính và nâng cấp 0.11

- Mở bằng thiết lập mặc định. Bấm + rồi −, thử thanh Pet size và kiểm tra Size trong Pets. Cỡ thật phải bằng số đã chọn tính theo đơn vị logic. Kéo nửa vòng trên hình pet, dùng mũi tên xoay thêm 15°, thử Home và Escape. Chuyển sang All motions sau khi đổi cỡ trong Pets và kiểm tra nút Actual size. Thử cửa sổ 375 px. Kiểm tra cả giao diện tối và tiếng Việt.
- TestPortraitCamera đối chiếu tọa độ khớp trong không gian khi xoay camera. TestPortraitConnected kiểm các vùng alpha tách rời lớn hơn bốn pixel ở 24 góc của từng pet đang ngồi. TestPortraitPadding kiểm lề quanh 36 khung ngồi. TestReuseSheetBuffer kiểm đổi pet và nền trong suốt. Các phép đo này không phát hiện mọi đường nối màu trong vùng lông.
- Trên Mac Apple Silicon, đã mở 0.10 trong thư mục người dùng tạm, chọn Shiba, ngôn ngữ vi, cỡ 143 và màu khác, thoát rồi mở 0.11. Giữ nguyên cả 19 trường cấu hình và chế độ thay mũi tên vẫn tắt. TestUpgradeFrom010 kiểm thêm việc không ghi đè tệp lúc mở.
- Nghe mẫu bằng `MIU_AUDIO=1 GOMAXPROCS=1 go test -p 1 -count=1 -run TestMotionSample ./internal/audio` rồi mở `dist/MiuStep-cues.wav`. Theo thứ tự là mèo kêu, rừ rừ, Golden, Shiba, thở, thỏ, dẫm, lăn, kéo, thả. Hiệu ứng tổng hợp theo thủ tục và không cần tải mẫu âm.

### Hiệu năng 0.11

Chạy `MIU_PROFILE=1 GOMAXPROCS=1 go test -p 1 -count=1 -v -run TestRenderProfile ./internal/animation`. Đường đi mô phỏng 120 Hz, bỏ 120 khung đầu, đo 960 lần cập nhật và vẽ cho từng trường hợp. Đơn vị là mili giây trên Mac Apple Silicon.

| Pet | Cỡ ảnh | Trung vị | p95 | p99 |
| --- | --- | ---: | ---: | ---: |
| Golden | 192 px | 0,79 | 0,95 | 1,55 |
| Golden | 368 px | 2,79 | 3,04 | 3,16 |
| Bobtail | 192 px | 0,53 | 0,61 | 0,65 |
| Bobtail | 368 px | 1,99 | 2,24 | 2,44 |

Đo bằng `/usr/bin/time -l` khi đóng cửa sổ thiết lập, chạy có giới hạn 15 giây và cỡ mặc định. Một lượt chủ yếu đứng yên vẽ 255 khung. CPU tiến trình chính là 0,89 giây trên 15,33 giây, khoảng 5,8% một lõi. RSS đỉnh 81,7 MiB, physical footprint đỉnh 20,1 MiB. Lượt có 524 khung hoạt động trong 730 khung dùng 1,70 giây CPU trên 15,19 giây. Các lượt ngắn này có cả khởi động và thoát. Máy đang có áp lực bộ nhớ và chạy cả bản trước ở tiến trình riêng. Không suy ra mức hao pin hay độ trễ đầu cuối.

Trong lần xác minh cuối với hồ sơ tạm trên Mac, ảnh đầu tiên của từng pet trả về qua API cục bộ sau 26–35 ms. Cả chuỗi khung ngồi về sau 552–825 ms, chưa kể thời gian trình duyệt giải mã. Đo bằng vmmap ở tiến trình app, physical footprint từ 19,6 MiB, đạt đỉnh 102,1 MiB và giảm về 47,2 MiB sau sáu giây không có yêu cầu mới. Cùng lần đo, RSS tăng từ 81,2 lên 160,7 MiB rồi giảm còn 133,3 MiB. Hai chỉ số dùng cách hạch toán khác nhau. Khi tự động chuyển liên tục qua toàn bộ thư viện, một mẫu RSS đạt 276 MiB. Các số này chỉ tính tiến trình MiuStep, chưa tính bộ nhớ trình duyệt và WebKit. Tránh kết luận bộ nhớ trả về máy ngay khi giải phóng biến trong Go.

Trên Ubuntu ARM64, trong Xvfb 1024 × 768 với compositor và giới hạn một CPU, đã cài DEB 0.10.0, nâng lên 0.11.0, thử kéo tệp GTK khi thay con trỏ, kiểm sự kiện, tạm dừng và phục hồi khi treo rồi gỡ gói. Đo riêng tiến trình app với `/usr/bin/time -v`. Trong 10 giây chủ yếu đứng yên, CPU 9%, RSS đỉnh 11.076 KiB. Trong 8 giây rê vòng tròn bằng X11 trên màn hình ảo, CPU 24%, RSS đỉnh 11.104 KiB, 478 khung, p95 nhịp cập nhật 23,68 ms và p95 đường vẽ 9,09 ms. Nhịp p95 dài hơn ngân sách 16,67 ms cho 60 Hz. Cần đo lại trên máy thật và tối ưu trước khi cam kết độ mượt. Không so trực tiếp với Mac vì môi trường và đường đi khác nhau.

### Đánh giá từ phía người dùng

- Khi chỉnh cỡ, cần thấy được kích thước thật ngay và vẫn có đường quay về chế độ trưng bày. Kiểm tra lại phím tắt khi nâng cấp và xác minh cấu hình cũ trước khi bật thay con trỏ.
- Ưu tiên tiếp theo là giảm chi phí dựng chuỗi khung khi đổi pet, đo nhịp khung trên phần cứng thật và kiểm kéo thả trên Finder, Explorer. Màu lông có thể còn lộ ranh giới khối ở góc khuất. Cần người dùng đánh giá nhịp tai, đuôi và tiếng kêu theo loài.
- Cần kiểm chọn chữ và thay đổi kích thước khi thay con trỏ. Còn thiếu tự ẩn theo ứng dụng, chế độ chia sẻ màn hình, cập nhật tự động có xác minh và kiểm thử trình đọc màn hình. Chưa có đích phát hành công khai.

## Cú lăn, khớp và kéo tệp 0.10

Trên macOS arm64, đã kiểm tra bộ thiết lập mặc định bằng tiếng Anh, chuyển qua tiếng Việt rồi quay về tiếng Anh và tải lại. Đã xem cửa sổ WebKit cùng giao diện sáng, tối và khung hẹp. Mỗi phép đo vẽ riêng từng pet lấy 960 mẫu. Với ảnh 368 px, thời gian ở phân vị 95 là 3,40 ms cho Golden và 2,38 ms cho Bobtail. Với ảnh 192 px, kết quả lần lượt là 1,23 ms và 0,64 ms. Các số này không đo toàn bộ độ trễ từ chuột đến màn hình.

Trên X11 ảo Linux arm64, đã cài, cài lại và gỡ gói DEB. Đã kiểm tra điểm bấm, tạm dừng, ứng dụng bị treo và kéo tệp qua GTK khi bật thay con trỏ. Chưa thử kéo tệp trên Finder và Explorer.

- Thử **Cuộn** với 8 hướng, tua 0,25×, dừng, bấm **Hiện xương** rồi tiến và lùi. So trục thân màu vàng, chân hai bên đỏ và xanh lam, tai xanh lục và đuôi tím. Đổi hướng chỉ thay ảnh xem. Nút tắt hiện xương khi rời màn hình xem thử. Thử thêm góc sau và nền tối.
- `TestRollTrajectory` kiểm hai chiều, giới hạn góc quay giữa hai mẫu và điểm kết thúc ở 30, 60, 120, 144 Hz. `TestRigProjection` kiểm đủ mốc và viền khi lăn. `TestLibrary` kiểm 10.200 khung. Đặt `MIU_ROLL=1` khi chạy `TestRollSheet` để tạo bảng ảnh. Phim `MiuStep-roll.mp4` đối chiếu hình và khớp, hai giây đầu ở tốc độ gốc, tám giây sau chậm một nửa.
- `TestMotionCues` kiểm số lần phát tín hiệu cuộn, giữ kéo, thả và tình huống cuộn khi đang kéo. `TestSound` kiểm WAV, biên độ và tắt âm. `MIU_AUDIO=1 GOMAXPROCS=2 go test -p 2 -count=1 -run TestMotionSample ./internal/audio` tạo `dist/MiuStep-cues.wav` gồm lăn, kéo, thả, không bật loa.
- `MIU_TEST_FILES=1 tests/x11.sh` cần thêm python3-gi, gir1.2-gtk-3.0. Xvfb có hai vùng GTK trao đổi URI tệp tạm. So nội dung đã sao chép trong lúc MiuStep thay con trỏ. Kiểm riêng Finder, File Explorer và trình quản lý tệp Linux trên máy thật. MiuStep không tham gia đọc, ghi hay nhận tệp.

## Tốc độ và quán tính 0.9

- Trong **Tất cả động tác → Rê và kéo**, thử 0,25×. So bước chậm ở khung 11, duỗi chân khi chạy quanh khung 30, chống chân giảm tốc ở khung 39, nghiêng khi quay ở khung 52 rồi kéo chậm và nhanh quanh khung 83 và 94. Xem cả năm pet ở cỡ thật. Hai chế độ xem thêm và 18 động tác có tổng cộng 6.600 khung.
- `TestLocomotion` thử bốn vận tốc tại 30, 60, 120 và 144 mẫu mỗi giây với ba tỉ lệ màn hình. Kiểm cả phanh và trở về trạng thái đứng. `TestBankAndDrag` kiểm hai chiều cua khi kéo nhanh và chế độ giảm chuyển động. Các tần số là đầu vào mô phỏng.
- `MIU_SPEED=1 GOMAXPROCS=2 go test -p 2 -count=1 -run TestSpeedSheet ./internal/animation` tạo bảng tư thế ở `dist/speed.png`. Sau `./demo.sh`, xem `dist/MiuStep-speed.mp4` dài 12 giây. Bobtail ở trên và Golden ở dưới. Tâm dấu chuyển từ vàng sang tối khi giữ nút. Bốn giây đầu chạy ở tốc độ thật của đường mô phỏng. Tám giây sau chiếu chậm một nửa.
- Thử trên desktop với chuột và bàn di cảm ứng, rê chậm theo dòng chữ rồi kéo nhanh, xoay tròn và dừng đột ngột. Kiểm điểm bấm khi đổi chiều, thả nút ngay lúc quay và sát cạnh màn hình. Bài thử mô phỏng chưa xác nhận độ trễ từ tay tới màn hình.

### Kết quả 0.9 trên Mac M1 Pro và X11 ảo

- Mac Apple Silicon qua Go test, vet, race và thử giao diện. Bài thử mở 18 mục, chuyển sang Rê và kéo, dừng ở khung 29 rồi mở Xoay 360°. Đã xem ảnh cửa sổ WebKit và thư viện trên Chrome. Trong lần chạy Golden 12,21 giây ở cỡ 96, ứng dụng vẽ 996 khung. Trong 897 mẫu hoạt động, p95 thời gian giữa các lần cập nhật là 12,27 ms và phần xử lý Go là 2,06 ms.
- Hai lượt quay mô phỏng, 960 mẫu mỗi cỡ. Lượt đầu khi máy bận, p95 cập nhật và vẽ Golden là 1,62 ms ở 192 px và 17,14 ms ở 368 px. Bobtail lần lượt 3,92 và 4,94 ms. Đo lại trên cùng mã cho Golden 1,23 và 3,56 ms, Bobtail 0,74 và 2,50 ms. Cỡ lớn có thể bị khựng khi máy bận. Chưa xác nhận 60 hoặc 120 fps ổn định trên màn hình.
- Ubuntu ARM64 qua Go test, vet, cài, cài lại, kiểm điểm bấm, sự kiện chuột, tạm ẩn, thử treo và gỡ trên X11 ảo. Linux amd64, Mac Intel và Windows x64, ARM64 mới biên dịch chéo.

## Hiệu ứng dẫm và chuyển động 0.8

- `TestImpactTiming` kiểm ba nút chuột ở 60 và 120 mẫu/giây cho cả bấm nhanh và giữ một giây. `TestImpactOptOutAndMarker` so ảnh bật tắt ở cả năm loài, kiểm phần thân đã đục và vùng quanh điểm bấm không thay đổi. `TestImpactPairAndCancel` kiểm giới hạn thời gian, khoảng cách, đổi nút, kéo, tắt riêng hiệu ứng, tắt dẫm và giảm chuyển động.
- `TestLiveRestSequence` đưa chuột qua chuỗi nghỉ, ngủ và thức, kiểm độ nghiêng đầu, lim dim, nằm, duỗi chân và mở miệng. Thư viện có 18 mục và chế độ xoay 360°, tổng cộng 6.000 khung cho năm loài. Dùng tốc độ 0,25× để so khung 3, 9, 15 và 23 khi bấm. Thử phím ẩn và di chuyển con trỏ qua mép màn hình sau đó.
- Ảnh `dist/impact.png` có hai hàng đầu minh họa cú dẫm trên nền sáng và tối. Hai hàng cuối lần lượt là bấm đúp, nghiêng đầu, lim dim, nằm, vươn vai và cất tiếng.

```sh
MIU_IMPACT=1 GOMAXPROCS=2 go test -p 2 -count=1 -run 'TestImpact|TestLiveRest|TestPawContact|TestRenderedDownstroke' ./internal/animation
```

### Thử cửa sổ thiết lập 0.8

Trên Mac, bài thử giao diện mở lần lượt 18 động tác và vòng xoay, dừng ở khung 9, bấm đúp trên vùng xem thử, tắt riêng hiệu ứng và kiểm ảnh được yêu cầu khi tắt. Kiểm nút bị vô hiệu hóa đúng lúc tắt dẫm hoặc giảm chuyển động. Đọc lại cấu hình sau khi tải lại trang rồi khôi phục mặc định và thoát ngay. Bài thử này từng phát hiện yêu cầu tải ảnh thu nhỏ khi dịch vụ đã dừng. Cửa sổ hiện hủy các yêu cầu cũ khi thay ảnh và khi thoát.

### Kết quả trên máy thử 0.8

- Mac M1 Pro qua Go test, vet, race và kịch bản giao diện. Quay mô phỏng 960 mẫu mỗi cỡ, p95 cập nhật và vẽ Golden 0,89 ms ở 192 px và 3,10 ms ở 368 px. Bobtail tương ứng 0,58 và 2,12 ms. Đây là phép đo vòng quay, chưa đo độ trễ từ nút chuột tới màn hình. Đoạn phim dẫm chậm 3 lần lấy từ khung 518 đến 839 của video mô phỏng 60 fps.
- X11 ảo Ubuntu ARM64 qua test, vet, cài lại, gỡ, tâm dấu, bấm, kéo, cuộn, tạm ẩn và treo. Mac Intel, Windows x64/ARM64 và Linux amd64 mới dựng chéo. Cần thử trên máy thật, nhất là bấm nhanh và thao tác qua mép màn hình.

## Tạo hình 0.7

- Đối chiếu hình ngồi của 0.4, bảng góc của 0.5 và 0.6 với cùng tư thế ở 0.7. So dáng đầu, tai, cổ và biểu cảm ở kích thước xem trước rồi kiểm lại ở 96 px. Ảnh chính diện là mốc cho Golden. Mắt, tỉ lệ đầu và các lọn lông đã được cách điệu để dễ nhận ra ở cỡ nhỏ. Không kèm ảnh tham khảo trong bộ cài hay ZIP nguồn.
- Bảng `dist/lineup.png` có đủ năm thú ở tư thế ngồi, đi góc chéo và ngủ. Hàng cuối kiểm ở 96 px trên nền tối. Bảng `dist/angles.png` có tám hướng mỗi loài. Kiểm cận cảnh mặt Golden bằng `dist/golden-portrait.png` và tua chậm vòng quay trong ứng dụng. Kiểm các mảng mặt không trượt lên tai, điểm sáng không xuất hiện ở gáy và vòng cổ không đứt khi nhìn từ sau.
- `TestBlinkOnSkull` đối chiếu khung mở và nhắm mắt ở cỡ 64, 96 và 192 px, hai góc trước và sau, đủ năm loài. Độ phủ phải giữ nguyên, vùng màu ở mặt phải thay đổi và phía sau đầu phải giống từng điểm ảnh. `TestOrbitSilhouette` đo tỉ số thay đổi điểm ảnh lớn nhất so với trung bình là 1,50 ở Golden và 1,44 ở Bobtail. Các phép kiểm phát hiện lỗi hình học. Vẫn cần đánh giá biểu cảm và độ tự nhiên khi rê chuột thực tế.

```sh
MIU_LINEUP=1 MIU_PORTRAIT=1 MIU_ANGLES=1 GOMAXPROCS=2 go test -p 2 -count=1 -run 'TestLineup|TestPortrait|TestDirectionSheet|TestBlinkOnSkull' ./internal/animation
```

### Kết quả trên máy thử 0.7

- Mac M1 Pro qua Go test, vet, race, kịch bản giao diện Chrome và xem ảnh WebKit. Đo quỹ đạo tròn theo cách của 0.6, 960 mẫu mỗi cỡ. P95 cập nhật và vẽ Golden ở 192 / 368 px lần lượt 0,82 / 2,97 ms. Bobtail 0,53 / 2,00 ms. Trong lần chạy ứng dụng 12,16 giây ở cỡ 96, có 370 mẫu hoạt động với p95 khoảng cách callback 11,14 ms và p95 xử lý trong Go 3,15 ms. Chưa đo độ trễ đầu cuối hoặc tốc độ hiển thị thực.
- Rà đoạn quay từ giây 4,5 và đoạn dẫm chân của video mô phỏng. Không có ảnh lặp theo độ sáng trong 179 cặp khung liên tiếp lúc quay của Golden và Bobtail. Khi nhìn nghiêng, tai Golden có thể che một phần mắt. Chân phía xa đôi lúc bị thân che.
- Ubuntu ARM64 X11 ảo qua kiểm thử, cài mới, cài lại, bấm, kéo, cuộn, tạm ẩn, treo và gỡ. Windows x64/ARM64, Linux amd64 và Mac Intel chỉ dựng chéo. Phạm vi thay con trỏ vẫn ở mức thử nghiệm trên Mac và X11.

## Kiểm tra phép quay 0.6

- Đối chiếu đoạn từ giây 4,5 đến 7,5 của video so sánh năm pet. Bản 0.5 co mõm và làm mờ cổ khi quay qua góc nghiêng. Bản 0.6 tính chiều sâu của mắt, tai, mõm, đuôi và bốn chân trong cùng hệ tọa độ. Kiểm lại từ góc trước, hai bên, góc chéo và sau. Gương mặt Golden được dựng theo ảnh nhìn thẳng. Độ dài thân, góc tai khi chạy và đuôi là diễn giải của dự án.
- `TestDepthOrder` đảo thứ tự vẽ hai khối. `TestProjection` kiểm tra xoay vật và xoay camera ngược hướng ở 72 góc. `TestOrbitSilhouette` cố định nhịp chân, so sánh 180 cặp khung liên tiếp mỗi loài, cách nhau 2°. Ở cỡ 96, tỉ số giữa thay đổi pixel lớn nhất và trung bình là 1,53 cho Golden và 1,40 cho Bobtail. Đây là phép phát hiện thay đổi đột ngột, không đo chất lượng thẩm mỹ hoặc tốc độ quét màn hình.
- Đã tái hiện lỗi nhận vòng bán kính 5,5 điểm thành lắc ở 60 Hz. Bộ nhận mới so sánh hành trình dọc và ngang giữa hai lần đảo chiều. `TestSmallOrbit` kiểm lại ở 60 và 120 mẫu/giây. Giữ các bài thử chuyển động, thao tác chồng nhau và cú dẫm của 0.5.
- Trong video Golden theo chuột, kiểm đoạn đảo chiều khi đang kéo ở giây 2,87. Trước khi giới hạn tầm với, chân trước từng đi ngang qua thân về phía đuôi. `TestDragReversal` kiểm tra 72 góc và 161 vị trí đích mỗi góc. Chân phải thu về khi đích nằm sau vai và với tới được điểm gần phía trước. Dấu bấm vẫn trùng vị trí đầu vào.
- Tạo ảnh Golden, bảng tám hướng và đo thời gian vẽ riêng bằng các lệnh bên dưới. Thử thêm `Tất cả động tác → Xoay 360°` ở 1× rồi 0,25×. Quan sát cổ, mắt và hai chân phía xa khi đi qua góc nghiêng. Trên desktop cần rê vòng thực ở nhiều tốc độ, nhất là lúc rời tư thế ngồi.

```sh
MIU_PORTRAIT=1 MIU_ANGLES=1 GOMAXPROCS=2 go test -p 2 -count=1 -run 'TestPortrait|TestDirectionSheet' ./internal/animation
GOMAXPROCS=2 go test -p 2 -run '^$' -bench 'BenchmarkRetina|BenchmarkGoldenOrbit' -benchmem ./internal/animation
```

### Kết quả trên máy thử 0.6

- Mac M1 Pro qua Go test, vet, race, kiểm thao tác giao diện bằng Chrome và xem ảnh WebKit. Video so sánh 0.5 bên trái và 0.6 bên phải dùng cùng đoạn mô phỏng 4,5–10 giây, 330 khung ở 60 fps. Trong đoạn quay, 179 cặp khung liên tiếp của từng bên Bobtail và Golden trong video 0.6 đều có thay đổi độ sáng. Đây là kiểm tra ảnh lặp trong video.
- Chạy riêng `Animator.Update` và `Draw` trên quỹ đạo tròn bán kính 170 điểm, bước thời gian 1/120 giây, 180 mẫu mỗi vòng. Bỏ 120 mẫu đầu, đo 960 mẫu mỗi trường hợp. P95 ở 192 / 368 px lần lượt là 1,10 / 4,60 ms cho Golden và 0,54 / 2,06 ms cho Bobtail. BenchmarkRetina và BenchmarkGoldenOrbit ở 192 px đo trung bình 557 và 1.001 µs mỗi lượt, số lần cấp phát trung bình làm tròn về 0.
- Chạy app Mac với Golden cỡ 96 trong 12,21 giây, tạo 268 khung. Trong 82 mẫu hoạt động, p95 khoảng cách giữa hai lần gọi vẽ là 13,04 ms và p95 xử lý trong Go là 1,12 ms. Mẫu hoạt động ít vì phần lớn thời gian chuột đứng yên. Chưa đo từ sự kiện chuột đến khi màn hình hiển thị khung mới. Chưa xác nhận 120 fps.
- X11 ảo trên Ubuntu ARM64 qua test, vet, cài, cài lại, kiểm tâm chấm và dấu chân tại (620, 431), bấm, kéo, cuộn, tạm ẩn, treo và gỡ. Mac Intel, Windows x64/ARM64 và Linux amd64 chỉ dựng chéo. Cần kiểm tra các tình huống khôi phục trên từng máy thật trước khi phát hành.

## Rà chuyển động 0.5

- Trước đây khi vẽ vòng tròn, đổi dấu vận tốc ngang làm thú cưng đổi phía theo hai mức. Xoay nhanh còn có thể bị nhận thành lắc. Độ lệch giờ thay đổi liên tục và bộ nhận lắc xét cả hành trình dọc. Bộ kiểm tra đường tròn chạy hai chiều, chu kỳ 0,54 / 1 / 2,4 giây, ở 60 và 120 mẫu/giây. Kiểm tốc độ quay, hướng tiến, góc cổ và trạng thái lắc. Kiểm thêm tám hướng, đổi hướng 180°, rê chậm và qua góc quay lưng.
- Khi giữ nút và rung 1 px, vị trí ngồi từng chuyển sang bước. Đã tách rung nhỏ trong lúc giữ khỏi tín hiệu bước. Kiểm nhấn trong một mẫu, giữ yên, chuyển sang kéo và nhả ở 60 và 120 Hz cho cả ba nút. Kiểm biên dưới của ảnh trước, trong và sau khi dẫm ở cả năm pet.
- So khung đầu và điểm khép vòng sau một chu kỳ. Kiểm viền và alpha 4.200 khung trong thư viện, thêm 2.700 khung khi chồng thao tác. Xem ảnh tám hướng để rà tai, mắt, mõm, đuôi và vùng tiếp giáp đầu với thân. Góc nghiêng và phía sau có thể che một phần chân. Hình dựng theo phép chiếu 2,5D, lông và bàn chân cách điệu. Đánh giá độ tự nhiên bằng mắt vẫn cần thử với người dùng trên màn hình thật.
- Chạy lệnh dưới đây để tạo ảnh `dist/angles.png` từ bộ vẽ thật. Chạy `./demo.sh` để tạo hai video mô phỏng 960 × 480 ở 60 fps. Video so sánh 840 khung có đoạn quay cận cảnh từ giây 4,5, bấm trái ở 8,8, phải ở 9,85, giữa ở khoảng 11,17 rồi bấm đúp. Video Golden 780 khung có dấu bấm độc lập. Cả hai dùng tín hiệu tổng hợp.

```sh
MIU_ANGLES=1 GOMAXPROCS=2 go test -p 2 -count=1 -run TestDirectionSheet ./internal/animation
```

### Kết quả trên máy thử 0.5

- Mac M1 Pro qua test, vet, race, kiểm thao tác Chrome và ảnh WebKit. Kiểm dừng vòng xoay ở khung 61/120, chuyển sang bấm ở khung 7/60 và tua chậm. Trong video cận cảnh, 179 cặp khung liên tiếp của mỗi thú có thay đổi độ sáng. Phép này chỉ phát hiện ảnh lặp trong đoạn phim, chưa xác nhận tốc độ trình bày của màn hình.
- Một lần chạy 12,26 giây, Golden cỡ 96, thiết lập đóng. Có 265 khung vẽ, CPU 0,78 giây user và 0,22 giây hệ thống, RSS tối đa 86.212.608 byte. P95 khoảng cách callback và p95 xử lý trong Go lần lượt là 13,36 / 1,16 ms khi hoạt động (78 mẫu), 10,91 / 3,59 ms khi nghỉ ngắn (140 mẫu), 12,39 / 5,74 ms khi ngủ (47 mẫu). Ứng dụng chủ động giảm số lần vẽ lúc nghỉ. Mẫu hoạt động ít, chưa đo khi rê liên tục và chưa tính ghép hình, hiển thị. Chưa xác nhận 120 fps.
- BenchmarkRetina trên cùng máy đo bộ vẽ Bobtail 192 px khoảng 613 µs mỗi khung trong 1.827 lượt, trung bình làm tròn 0 lần cấp phát mỗi lượt. Khối lượng tính bề mặt, bóng và chi tiết tăng so với 407 µs ở 0.4. Không so trực tiếp số liệu toàn ứng dụng khi tỷ lệ thời gian hoạt động và nghỉ khác nhau.
- Ubuntu ARM64 X11 ảo qua test, vet, cài mới, cài lại và gỡ. Tâm chấm 13 px và dấu chân 25 px đều trùng (620, 431), cửa sổ bên dưới nhận bấm, kéo, cuộn. Tạm ẩn và thử treo qua kiểm tra tự động. Linux amd64, macOS Intel và Windows x64/ARM64 chỉ dựng chéo. Chưa thử ẩn con trỏ trên máy Windows, chưa hỗ trợ Wayland. Phạm vi phục hồi macOS đã thử trước đó xem mục 0.4.

## Bằng chứng 0.4

- Mac Apple Silicon qua go test, go vet, race và kiểm giao diện. Chrome headless kiểm lọc theo nhóm, chọn Golden, 12 nút động tác, dấu chân, cỡ thật, tạm dừng, lưu và đặt lại. Mở WebKit trong hồ sơ tạm để kiểm ảnh cửa sổ thực.
- Clip so sánh năm pet có 660 khung. Clip riêng Golden có 780 khung với tọa độ bấm độc lập. Cả hai là mô phỏng 960 × 480 tại 60 fps. Có kiểm tra phần đệm trong suốt vượt biên ảnh.
- Mô phỏng giữ nút ở 60 và 120 Hz bao gồm cạnh trên, giữa và sát cạnh dưới màn hình. Kiểm cấu hình cũ dùng thư mục tạm. Chưa kiểm nâng cấp bộ cài trên tất cả các máy.

- X11 ảo Ubuntu ARM64 qua test, vet, cài mới, cài lại và gỡ. Tại (620, 431), cửa sổ chấm 13 × 13 bắt đầu ở (614, 425) và dấu chân 25 × 25 bắt đầu ở (608, 419). Cửa sổ xev nhận bấm, kéo và cuộn. Phím tắt hủy thay thế và thử treo tiến trình chính đã qua. Windows x64 và ARM64 mới vet, biên dịch và đóng gói NSIS. Linux amd64 và macOS Intel mới dựng chéo.
- Trên Mac, hồ sơ tạm dùng Golden và dấu chân. Ba lần gọi trình phát tiếng sủa, phản hồi bấm và nhịp thở kết thúc không báo lỗi ở mức âm 1% của app. Đã kiểm tiến trình phục hồi thoát khi tạm ẩn, treo, buộc dừng và thoát ứng dụng. Cần quan sát thêm con trỏ thật và nghe thử trên thiết bị đích.

### Hiệu năng 0.4

Một lần chạy trên M1 Pro, Golden cỡ 96, cửa sổ thiết lập đóng. Trong 12,19 giây thực, CPU 2,21 giây user và 0,53 giây hệ thống, RSS tối đa 84.361.216 byte. Với 1.001 mẫu hoạt động, p95 khoảng cách callback 11,92 ms và p95 từ đầu callback Go đến hết bộ vẽ 4,00 ms. 84 mẫu nghỉ ngắn có p95 tương ứng 13,69 và 6,03 ms. Chưa đủ mẫu ngủ. BenchmarkRetina đo riêng bộ vẽ Bobtail 192 px khoảng 407 µs mỗi lần trong 2.707 lượt. Các phép đo này chưa gồm ghép hình và quét màn hình. Bộ vẽ, giống thú và tải máy khác mốc cũ, không dùng để kết luận toàn ứng dụng nhanh hơn.

## Kiểm lại giao diện macOS

Dựng bằng `./build-mac.sh`. Với Node, Chrome và module tùy chọn `playwright-core` trong đường tìm của Node, chạy `node tests/studio-mac.cjs` từ gốc dự án. Bài thử mở app bằng HOME tạm, điều khiển giao diện qua Chrome headless, kiểm đổi thú và màu, tốc độ, tua, lưu, đặt lại, tạm ẩn và thoát. Ảnh kiểm nằm trong dist. Bản phát hành không phụ thuộc vào Node. Thử riêng cửa sổ WebKit khi thay CSS hoặc kích thước.

## Mốc 0.2


Ngày 30/12/2026. Kết quả chỉ áp dụng cho môi trường ghi trong bảng.

| Đích | Đã kiểm | Còn thiếu |
| --- | --- | --- |
| Mac Apple Silicon | M1 Pro, macOS 27.2.1, Go test, vet, race. App ký ad hoc, cửa sổ WebKit, tạm ẩn, phím đăng ký, lưu thiết lập. Thử tiến trình phục hồi. | Xác nhận bằng mắt ẩn và hiện mũi tên trên ứng dụng khác, độ trễ đầu cuối, kéo và chọn chữ, sleep/wake, lock, Spaces, nhiều màn hình, nâng cấp bản cũ, notarization. |
| Mac Intel | Cross-build x86_64 trong Universal. | Máy Intel thật, đầy đủ ca bên dưới. |
| Windows 10 và 11 x64 | Vet, cross-build executable và NSIS. | Máy thật, cài/gỡ, tray sau khi Explorer khởi động lại, DPI, âm thanh. Mũi tên hệ thống luôn hiện. |
| Windows 10 và 11 ARM64 | Vet, cross-build ARM64 và NSIS. | Kiểm riêng khả năng chạy bộ cài, ứng dụng, phím tắt và fallback trên từng phiên bản. |
| Ubuntu 24.04 ARM64 X11 | Container, Go 1.22, test và vet. Cài, cài lại cùng phiên bản và gỡ DEB. Xvfb 1024×768, xcompmgr, xev nhận click tại (620,431), kéo tới (625,432), cuộn, dấu 13×13 ở (614,425), phím ẩn và hủy thay thế khi treo. | Desktop thật, compositor, cắm rút màn hình, nâng cấp khác phiên bản, âm thanh, menu cài/gỡ đồ họa, trạng thái mũi tên vật lý. Polling có thể bỏ lỡ click ngắn. |
| Linux x64 X11 | Cross-build DEB amd64. | Chưa chạy. |
| KDE Wayland | Từ chối mở overlay, giữ chuột gốc. | Chưa thử phiên KDE thật hay tích hợp KWin. |
| GNOME Wayland | Cùng đường từ chối, không đọc thiết bị đầu vào trực tiếp. | Chưa thử phiên GNOME thật hay tích hợp Shell. |

## Phép đo cục bộ 0.2

Một lần chạy thử trong quá trình phát triển trên M1 Pro ở cỡ 96, không mở thiết lập, 12,32 giây thực, CPU 1,70 giây user và 0,45 giây hệ thống, RSS tối đa 78.610.432 byte. 937 mẫu hoạt động có p95 khoảng cách callback 11,58 ms và xử lý đến hết bộ vẽ 2,19 ms. 91 mẫu nghỉ ngắn lần lượt 27,20 và 4,69 ms. Chưa đủ mẫu ngủ và chưa đo CPU riêng mỗi trạng thái. Không dùng các số này để chứng nhận 120 Hz, FPS màn hình hoặc độ trễ bấm. BenchmarkRetina 192 px từ khoảng 708 xuống 547 µs, ảnh sáu tư thế giữ nguyên. Đo lại bằng lệnh sau.

```sh
GOMAXPROCS=2 go test -p 2 -bench BenchmarkRetina -benchmem ./internal/animation
MIU_TURN=1 GOMAXPROCS=2 go test -p 2 -count=1 -run TestTurnSheet ./internal/animation
dist/MiuStep.app/Contents/MacOS/MiuStep -duration 30s
```

Giao diện đã render trong WebKit và Chrome headless, có kiểm bố cục 375 px, sáng và tối. Video mô phỏng 660 khung, 60 fps. Bảng quay đầu 96 px đã xem trên nền sáng, tối và caro. Hình tĩnh và video không thay thế kiểm trực tiếp.

## Quy trình trước phát hành

1. Dùng tài khoản thử trống trên từng hệ. Cài mới, mở lại sau lưu, thử khôi phục mặc định, chỉ bật đăng nhập trong tài khoản thử. Nâng cấp từ phiên bản trước, gỡ và đăng nhập lại. Kiểm không còn tiến trình, mục khởi động hoặc thay đổi thiết lập chuột.
2. Đặt màn hình phụ bên trái, đổi DPI 100/125/150/200%, thử 60 và 120 Hz riêng. Chọn chữ nhỏ, kéo tệp qua hai màn hình, thay kích thước cửa sổ, bấm phải và cuộn. So tọa độ nhận với dấu bấm và kiểm không lấy focus. Đo độ trễ bằng quay tốc độ cao trên nội dung thử, ghi CPU, RAM, p95 khi rê, nghỉ và ngủ riêng.
3. Kiểm cả hai chế độ. Thử phím trùng, tạm dừng, thoát, treo và dừng cưỡng bức tiến trình chính, lỗi tiến trình phụ, mất compositor, khóa, ngủ, đổi Space và rút màn hình. Quan sát mũi tên thực sự trở lại. Nếu không chắc chắn, tắt thay thế và không công bố hỗ trợ.
4. Dùng bàn phím, trình đọc màn hình, tăng tương phản, giảm trong suốt, giảm chuyển động. Thử âm lượng 0, click dồn, tắt ngay, mất thiết bị phát. Kiểm thao tác ngoại tuyến và không ghi dữ liệu input.
5. Trên Linux dùng `tests/x11.sh /đường/dẫn/miustep` với Xvfb, xcompmgr, xdotool, x11-utils. Script tạo màn hình ảo riêng. Bộ kiểm này không chứng nhận phiên desktop thật.
