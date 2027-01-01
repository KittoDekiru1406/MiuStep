# MiuStep · 0.14.0 preview

[English](README.md) · [Đóng góp](CONTRIBUTING.md) · [Báo lỗi bảo mật](SECURITY.md) · [Thay đổi](CHANGELOG.md)

MiuStep đặt một thú cưng cạnh con trỏ. Có sáu lựa chọn gồm mèo Japanese Bobtail, mèo lông ngắn, Shiba Inu, Golden Retriever, thỏ tai dài và chiến binh Storm. Mỗi nhân vật có ba màu và nhớ lựa chọn gần nhất. Một pet theo chuột tại một thời điểm. MiuStep dựng cả sáu nhân vật bằng hình khối 3D ngay trên máy, không cần cài Blender.

Mã, hình và âm thanh do dự án tạo được cấp phép [MIT](LICENSE). Xem [NOTICE](NOTICE) cho thành phần đi kèm và [danh mục quyền tài nguyên](docs/assets.md) cho hình ảnh và âm thanh.

Bản 0.14.0 cho phép chọn chế độ tiết kiệm pin, tạm ẩn pet khi họp hoặc tự ẩn trong ứng dụng đã chọn. Bạn có thể chỉnh riêng âm lượng tiếng gọi, tiếng bấm và tiếng bước chân.

**Đang dùng [0.12.3](https://github.com/KittoDekiru1406/MiuStep/releases/tag/v0.12.3) hoặc cũ hơn?** Thoát MiuStep và cài đè thủ công lần này. Từ 0.13.0, mở **Thiết lập → Chung → Cập nhật** để kiểm tra [cập nhật có chữ ký](docs/updates.md) ngay hoặc bật kiểm tra hằng ngày. Ứng dụng chỉ tải khi bạn chọn. Bản Mac ký ad hoc vẫn cần cài thủ công.

## Tải bản thử 0.14.0

Bản DMG dùng chung cho Mac Intel và Apple Silicon từ macOS 13. Phản ứng với touchpad phụ thuộc vào sự kiện chuột do Windows gửi và vẫn cần kiểm tra trên máy thật.

| macOS | Windows 10/11 | Ubuntu / Debian · X11 |
| :---: | :---: | :---: |
| **[Universal DMG](https://github.com/KittoDekiru1406/MiuStep/releases/download/v0.14.0/MiuStep-mac-universal.dmg)** | **[x64 EXE](https://github.com/KittoDekiru1406/MiuStep/releases/download/v0.14.0/MiuStep-windows-amd64-setup.exe)** · **[ARM64 EXE](https://github.com/KittoDekiru1406/MiuStep/releases/download/v0.14.0/MiuStep-windows-arm64-setup.exe)** · **[x86 EXE (Windows 10)](https://github.com/KittoDekiru1406/MiuStep/releases/download/v0.14.0/MiuStep-windows-386-setup.exe)** | **[x64 DEB](https://github.com/KittoDekiru1406/MiuStep/releases/download/v0.14.0/MiuStep-linux-amd64.deb)** · **[ARM64 DEB](https://github.com/KittoDekiru1406/MiuStep/releases/download/v0.14.0/MiuStep-linux-arm64.deb)** |

Trên Windows và Linux, chọn **x64** nếu máy dùng Intel hoặc AMD, **ARM64** nếu dùng chip Arm. Chỉ chọn **x86** cho Windows 10 bản 32 bit. Thoát bản cũ trước khi cài. Trên Mac, kéo MiuStep vào Applications. Trên Windows, chạy tệp EXE. Trên Ubuntu, mở tệp DEB trong trình cài phần mềm.

**Trước khi cài** — Bản Mac ký ad hoc và chưa được Apple công chứng. Bộ cài Windows chưa ký. Giữ nguyên các tính năng bảo vệ của hệ điều hành. Đã chạy ứng dụng trên Mac Apple Silicon và X11 ảo Ubuntu ARM64. Linux x64 đã chạy qua giả lập. Windows và Mac Intel mới được biên dịch. Chưa hỗ trợ Wayland.

[Ghi chú phát hành](https://github.com/KittoDekiru1406/MiuStep/releases/tag/v0.14.0) · [Mã kiểm tra SHA-256](https://github.com/KittoDekiru1406/MiuStep/releases/download/v0.14.0/SHA256SUMS) · [Kết quả kiểm thử](docs/testing.md)

![Màn hình chính với mèo tam thể và sáu động tác](docs/home.png)

## Cài đặt, cập nhật và gỡ

Mở **Settings → General → Updates** để xem phiên bản và hướng dẫn cho máy đang dùng. Người dùng 0.12.3 cần cài bản mới thủ công lần đầu. Trên Mac, mở DMG mới, kéo app vào Applications, chọn Replace rồi mở lại từ Applications. Mở trực tiếp từ DMG sẽ không cập nhật bản đã cài. Trên Windows, chạy bộ cài mới cùng tài khoản. Trên Linux, dùng trình quản lý gói cài DEB mới cùng kiến trúc. Kiểm tra lại pet và phím tắt sau khi nâng cấp. Nếu gặp lỗi, thoát rồi cài lại bản trước và giữ nguyên tệp thiết lập.

Thoát bản cũ trước khi cài đè. Nếu đổi nơi cài hoặc gỡ, hãy tắt **Mở khi đăng nhập** trước. Sao lưu tệp thiết lập trước khi hạ phiên bản.

| Hệ | Cài và mở thiết lập | Gỡ |
| --- | --- | --- |
| macOS | Mở DMG phù hợp, kéo MiuStep vào Applications, mở app. Chọn **Miu → Thiết lập** trên thanh menu. Chỉ ký ad hoc, chưa notarize. Nếu macOS chặn, dùng bản tự build từ nguồn đã kiểm tra. | Thoát qua menu Miu, đưa app vào Thùng rác. |
| Windows 10/11 | Chạy setup amd64 cho x64 hoặc arm64 cho ARM64. Bản chưa ký, cài cho tài khoản hiện tại. Mở từ Start, chọn **Settings** trong khay hệ thống. | Dùng Installed apps → MiuStep → Uninstall, chọn giữ hoặc xóa cấu hình. |
| Ubuntu X11 | Mở gói DEB đúng kiến trúc bằng trình cài phần mềm. Cần compositor, Shape, XFixes, trình duyệt và ALSA. Mở biểu tượng MiuStep lần nữa để vào thiết lập. | Thoát trong thiết lập rồi gỡ bằng trình quản lý phần mềm. |

Trên Windows và Linux, thiết lập mở trong trình duyệt mặc định. Nếu trình duyệt không mở, chạy từ terminal với `-no-open` ở bản có console để lấy URL tạm. Không chia sẻ URL này. Trên X11 có thể dừng bằng Ctrl+C khi chạy từ terminal. GNOME Wayland và KDE Wayland chưa được hỗ trợ.

Thiết lập nằm trong `MiuStep/settings.json` dưới `~/Library/Application Support`, `%APPDATA%` hoặc `$XDG_CONFIG_HOME` (mặc định `~/.config`). Nếu quên tắt mở khi đăng nhập, xóa riêng `~/Library/LaunchAgents/local.miustep.desktop.plist`, `MiuStep.cmd` trong thư mục Startup của tài khoản Windows hoặc `autostart/miustep.desktop` dưới thư mục cấu hình Linux. Xóa thư mục cấu hình MiuStep sau khi thoát để đặt lại dữ liệu.

Trên Mac, mở ứng dụng trực tiếp để vào thiết lập. Mặc định gói Universal chứa mã cho cả hai dòng chip. Dùng `MIUSTEP_ARCH=arm64 ./packaging/mac.sh` để dựng riêng cho Apple Silicon hoặc `MIUSTEP_ARCH=amd64 ./packaging/mac.sh` cho Intel. Sau khi chép ứng dụng vào Applications có thể tháo ổ đĩa ảo và xóa DMG để tiết kiệm dung lượng.

Để kiểm tra tệp tải, so SHA-256 của đúng gói với dòng tương ứng trong `SHA256SUMS`. [Hướng dẫn kiểm tra, cập nhật và xử lý lỗi](docs/install.md) có lệnh cho từng hệ. [Ma trận kiểm thử](docs/release.md) phân biệt bản biên dịch và bản đã chạy.

## Bắt đầu

Giao diện mặc định dùng tiếng Anh. Để chuyển sang tiếng Việt, mở **Settings → General → Language → Tiếng Việt**. Cửa sổ tự tải lại sau khi lưu.

Ở màn hình chính, dùng **Pet size** hoặc − và + để đổi cỡ pet cạnh chuột. Khi chỉnh cỡ, hình xem thử chuyển về kích thước thật. Chọn **Enlarge** để trở lại chế độ trưng bày. Nút phóng to ở góc phải chỉ mở rộng vùng xem. Kéo ngang trên pet hoặc dùng phím mũi tên trái và phải để xoay. Phím Home đặt lại góc nhìn. Kéo ngang trên đĩa để xoay đủ 360°. Thả chuột để giữ góc đang xem. Nhấn Escape để thoát chế độ phóng lớn. Khi đang thay con trỏ ở bản 0.12.3, lần nhấn Escape đầu tiên trong cửa sổ thiết lập sẽ trả lại mũi tên.

1. Mở **Thú cưng** hoặc bấm ảnh tròn góc trên. Chọn màu, cỡ và độ hiển thị. Để chọn Golden Retriever đực, bấm **Chó → Golden**. Có ba màu mật ong, kem sữa và nâu đỏ. Trên Mac và Windows, có thể đổi nhanh thú cưng từ menu Miu hoặc khay hệ thống. Mặc định dùng mũi tên thật, tắt âm và không mở khi đăng nhập.
2. Bấm một trong sáu hình dưới thú cưng hoặc mở **Tất cả động tác** để xem 18 tư thế và phản ứng. Dùng **Rê và kéo** để xem thú cưng đổi dáng theo tốc độ. Cụm tám mũi tên đổi hướng nhìn, hai nút ngoài rìa đổi từng khung hình. Dùng **Cỡ thật** để kiểm trên các nền khác nhau. Thử ở tốc độ 1×, 0,5× hoặc 0,25×. Kéo thanh thời gian để dừng ở một khung. Vào **Thiết lập → Động tác** để chỉnh độ bám con trỏ hoặc tắt riêng phản ứng bấm, cuộn, lắc. Trong **Con trỏ**, chọn bên trái, phải hoặc tự đổi bên.
3. Vào **Âm thanh** để nghe thử từng tiếng, chọn âm lượng và bật phản hồi. **Tắt âm ngay** dừng tiếng đang phát. Miu không chỉnh âm lượng hệ thống.
4. Nhấn **Control + Option + M** trên Mac hoặc **Ctrl + Alt + M** trên Windows và X11 để tạm ẩn hoặc hiện lại. Trong **Chung**, có thể đổi M thành J nếu trùng phím. Thử phím trước khi thay con trỏ.
5. Chọn **Thoát MiuStep** để dừng. Đóng cửa sổ thiết lập vẫn giữ thú cưng chạy. Miu có thể xuất hiện khi chia sẻ màn hình.

**Rê chậm** để thấy thú cưng hạ vai, bước ngắn. Tăng tốc dần để chuyển sang chạy. Khi bạn vẩy nhanh, thân co lại rồi duỗi ra theo nhịp chân. Khi vào cua, đầu dẫn hướng, thân nghiêng vào trong và đuôi theo sau. Dừng gấp để thấy chân trước chống lại, hông hạ xuống rồi trở về tư thế nghỉ.

**Cuộn** lên hoặc xuống để lăn theo hai chiều. Pet nhún vai, cuộn chân rồi duỗi ra khi chạm đất. Muốn xem kỹ, mở **Tất cả động tác → Cuộn**, chọn **Hiện xương** và một trong tám hướng. Dùng hai nút mũi tên để xem từng khung. Khi dừng, đợi một nhịp để ảnh 768 px hiện lên. Trong cảnh **Rê và kéo**, tám hướng đổi góc máy quanh đường đi mô phỏng.

**Giữ và kéo** chậm để thấy hai chân trước vươn theo điểm kéo. Kéo nhanh để thấy thân duỗi dài và chân sau đạp mạnh hơn. Khi thả, pet nhún lại rồi trở về dáng đi. Kéo tệp, chọn văn bản và kéo cửa sổ dùng chung phản ứng. MiuStep dựa vào nút chuột và quãng dịch chuyển. Chương trình không đọc tên hay nội dung tệp, cũng không biết ứng dụng đích có nhận tệp hay không.

**Âm thanh** mặc định tắt. Chọn âm lượng lớn hơn 0 rồi bấm **Nghe thử** hoặc từng nút bên dưới. Bật **Âm khi tương tác** để nghe tiếng bấm, ngủ và thức. Bật thêm dòng thứ hai để nghe bước chân, chạy nhanh, lắc, lăn, kéo và thả. Khi kéo liên tục, chỉ có một âm sau 0,32 giây. Tiếng thả báo bạn đã nhả nút. Các âm tự động phát lần lượt và có khoảng nghỉ để hạn chế chồng tiếng.

**Storm** nằm trong nhóm **Anh hùng**. Bấm trái và phải để vung rìu và búa tương ứng, bấm giữa để dùng cả hai. Tắt hiệu ứng va chạm để ẩn tia sét.


Bấm trái hoặc phải để dẫm một chân trước, bấm giữa để dẫm cả hai. Giữ yên để chân tì xuống. Giữ và di chuyển quá 3 điểm để chuyển sang tư thế kéo. Ngưỡng này chỉ điều khiển hình động. Ứng dụng đang dùng vẫn nhận thao tác chuột trực tiếp.

**Khi chân chạm xuống**, các tia ngắn bật ra rồi một vòng mảnh lan dưới chân. Bấm đúp nhấn mạnh nhịp thứ hai. Bạn có thể bấm đúp trực tiếp lên hình lớn trong cửa sổ thiết lập để xem thử. Giữ yên chỉ phát hiệu ứng một lần. Để giữ động tác nhưng tắt tia và vòng, vào **Thiết lập → Động tác → Tia và vòng lan khi dẫm**. Giảm chuyển động cũng tắt hiệu ứng. Vòng này đi theo chân, còn tâm dấu con trỏ luôn chỉ điểm bấm.

| Thao tác | Tư thế và phản ứng trong thư viện |
| --- | --- |
| Di chuyển | Đi bộ, chạy |
| Bấm hoặc kéo | Bấm trái, phải, giữa, bấm đúp, giữ và kéo |
| Cuộn hoặc lắc | Lăn, lắc nhẹ, lắc mạnh rồi ngã |
| Dừng chuột | Ngồi nghỉ, nghiêng đầu, lim dim, nằm xuống, ngủ |
| Rê lại sau khi ngủ | Thức dậy, vươn vai, cất tiếng |

Vươn vai và cất tiếng là hai phần của lúc thức dậy có thể xem riêng. Chỉ phát âm thanh tương tác khi đã bật âm. Khi bật âm, nhấp đúp hoặc bấm nút giữa để nghe thú kêu. Hai mèo có tiếng kêu hai nhịp riêng. Với Storm, chuột trái chém rìu, chuột phải đập búa và nút giữa đánh sấm. Khi thức dậy, chiến binh hô vang. Chọn **Tất cả động tác → Cất tiếng** để nghe lại khi đã bật âm. MiuStep chưa nhận biết ứng dụng đang tải hay phản ứng với phím âm lượng.

**Thay mũi tên** là thử nghiệm trên Mac và X11. Tâm chấm, vòng tròn hoặc đệm giữa dấu chân đánh dấu điểm bấm, không đi theo quán tính của mèo. Dấu này không mô tả kiểu chọn chữ hoặc hướng đổi kích thước. Không dùng cho việc cần độ chính xác cao khi chưa kiểm tra trên màn hình của bạn. Nếu thấy hai con trỏ, dấu trễ hoặc biến mất, dùng phím ẩn, **Trả lại mũi tên** hoặc thoát. Khi ứng dụng chính bị treo, tiến trình phụ yêu cầu hiện lại con trỏ sau khoảng 350 ms không nhận tín hiệu. Nếu cần, kết thúc MiuStep trong trình quản lý tiến trình. Mỗi lần mở lại luôn dùng mũi tên thật.

![Các tư thế của sáu nhân vật](docs/poses.png)

## Hiệu năng, tập trung và âm thanh

- **Động tác → Hiệu năng** tự chọn Mượt khi cắm điện, Cân bằng khi dùng pin. Cân bằng và Tiết kiệm pin giới hạn tư thế mới ở 60 và 30 lần/giây khi rê đều. Dấu bấm vẫn theo nhịp lấy mẫu. Khi bấm hoặc đổi hướng gấp, ứng dụng có thể vẽ nhanh hơn.
- **Chung → Tập trung** tạm ẩn 15, 30 hoặc 60 phút. Bấm **Tiếp tục** để hiện sớm. Khi hiện lại, pet đi cạnh mũi tên. Có thể ẩn khi toàn màn hình hoặc khi dùng các ứng dụng trong danh sách. Phân cách tên bằng dấu phẩy. Dùng tên ứng dụng trên Mac, tên tệp .exe trên Windows và tên lớp WM_CLASS trên X11. Danh sách lưu trên máy. Khi chia sẻ màn hình, hãy chủ động ẩn trước vì một số ứng dụng không báo toàn màn hình.
- **Chung → Hiệu năng trực tiếp** hiển thị CPU theo một lõi, RAM thường trú, số lần gửi vị trí, số tư thế mới và p95 thời gian xử lý khung trong ứng dụng. **Âm thanh → Trộn âm thanh** chỉnh riêng tiếng kêu, tiếng chạm và chuyển động. Trên Mac và X11, **Phóng to dấu bấm** giữ nguyên tâm.

## Dựng từ nguồn

Go 1.22 trở lên, không có dependency Go bên ngoài. Cần Xcode Command Line Tools trên Mac. Trên Ubuntu cài gcc, libc6-dev, libx11-dev, libxext-dev, libxrender-dev, libxi-dev, libxfixes-dev và dpkg-dev. Đóng gói Windows từ shell POSIX cần NSIS. Các lệnh đóng gói tạo tệp trong `dist/`. Khối lệnh dưới đây dùng shell POSIX. Trên Windows xem [hướng dẫn PowerShell](docs/install.md#windows). Chỉ bật tự khởi động sau khi đã cài ở vị trí cố định.

```sh
export GOMAXPROCS=2
go test -p 2 ./...
go vet -p 2 ./...
go run -p 2 ./cmd/miustep -duration 10s
# Chọn lệnh phù hợp với máy dựng
./build-mac.sh
./packaging/mac.sh
./packaging/linux.sh
./packaging/windows.sh
# Cần ffmpeg và ffprobe để tạo bốn video mô phỏng. MiuStep-speed.mp4 phát cùng đường chuột ở 1× và 0,5×.
./demo.sh
# So bản vẽ với khớp trong MiuStep-roll.mp4. Tạo riêng tệp âm mẫu trong dist/.
MIU_AUDIO=1 go test -p 2 -count=1 -run TestMotionSample ./internal/audio
python3 packaging/source.py
```

Ứng dụng không cần tài khoản, không gửi dữ liệu ra dịch vụ bên ngoài. Có máy chủ HTTP nội bộ chỉ lắng nghe trên 127.0.0.1 bằng cổng ngẫu nhiên. Không ghi quỹ đạo chuột, nội dung bàn phím hoặc ảnh màn hình. [Kiến trúc](docs/architecture.md) · [Đóng góp](CONTRIBUTING.md)
