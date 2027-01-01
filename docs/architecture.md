# Kiến trúc MiuStep

| Thư mục | Trách nhiệm |
| --- | --- |
| cmd/miustep | Điểm vào, nhịp cập nhật, điều phối cấu hình, HTTP cục bộ và vòng đời ứng dụng. Các tệp theo hậu tố hệ điều hành nối AppKit, Win32 hoặc Xlib. |
| internal/animation | Sample nhận một mẫu tức thời. Animator.Update tích lũy trạng thái chuyển động, trả về tín hiệu âm và thời gian nghỉ. Draw ghi BGRA nhân alpha vào bộ đệm tái sử dụng. Bộ vẽ cũng dựng icon, ảnh tư thế và video. |
| internal/audio | Tổng hợp PCM mono, khóa phát đơn âm, giới hạn tần suất. AVAudioPlayer nhận NSData trên Mac, aplay đọc WAV từ stdin trên Linux, PlaySoundW nhận bộ đệm trên Windows. Âm lượng nhóm áp dụng cả khi nghe thử. |
| internal/config | Kiểm tra giá trị, ghi qua tệp tạm và đổi tên, quản lý mục đăng nhập theo người dùng. Không lưu lựa chọn ẩn con trỏ. |
| internal/ui | HTML, CSS, JS đóng trong executable. Mac dùng WKWebView có bộ nhớ phiên riêng. Các hệ khác mở trình duyệt. |
| packaging, tests | Công thức tạo bộ cài và nguồn, kiểm tích hợp X11 trên màn hình ảo. Test đơn vị nằm cùng gói Go. |

## Hợp đồng tích hợp

Luồng giao diện hệ điều hành luôn giữ OS thread. Gửi tọa độ và biên màn hình trong cùng hệ trục, y tăng xuống dưới. Trên Windows truyền thêm hệ số DPI. Vị trí thân mèo được làm mượt, dấu bấm dùng trực tiếp mẫu chuột. Không phát sinh sự kiện chuột thay người dùng. Khi thêm giống mèo, giữ logic lấy mẫu và hợp đồng BGRA, tách hình dạng khỏi bộ điều khiển chuyển động. Thêm test kích thước, alpha và hướng quay trước khi cho chọn trong giao diện.

Trên X11, `XQueryPointer` cung cấp tọa độ và nút đang giữ. Khi máy chủ cho phép, ứng dụng nhận thêm `XI_RawButtonPress` từ [XInput2](https://www.x.org/releases/current/doc/inputproto/XI2proto.txt) để bắt cú bấm và cuộn ngắn giữa hai lần đọc. Mỗi khung chỉ giữ cờ nút và hướng cuộn gần nhất. Không đăng ký chuyển động thô hay phím gõ. Khi XInput2 không khả dụng, vẫn lấy mẫu như cũ và có thể bỏ lỡ thao tác ngắn.

Các lệnh từ giao diện dùng POST, kiểm Host, Origin và khóa phiên ngẫu nhiên. Không mở CORS. Chỉ tệp tĩnh đọc được bằng GET. Không ghi khóa vào cấu hình. Tắt mạng bên ngoài vẫn dùng được. Trình duyệt có thể lưu thông tin phiên. Trên máy dùng chung, đóng thẻ và thoát ứng dụng sau khi dùng.

Khi tạm ẩn trên X11, ứng dụng dừng nhịp vẽ và dùng poll để chờ sự kiện từ kết nối X tối đa 200 ms. Phím tắt đánh thức vòng lặp ngay khi có sự kiện. Mỗi lần hiện lại buộc gửi lại ảnh trước khi cho phép dùng lại nội dung.

Trên Windows 64 bit, đọc thông điệp WM_INPUT hiện tại trước rồi lấy tối đa một bộ đệm bổ sung nếu có raw input đang chờ. Kiểm kích thước và căn từng khối trước khi đọc nút và cuộn. Bản 32 bit vẫn dùng GetRawInputData từng thông điệp, kể cả khi chạy trong WOW64.

## Điều phối hoạt ảnh và tập trung

`engine.frame` luôn bước mô phỏng trước khi xét giới hạn vẽ. `poseClock` giữ hạn vẽ kế tiếp theo thời gian thực. Khi rê đều, Smooth vẽ mỗi nhịp, Balanced tối đa 60 tư thế/giây và Battery saver tối đa 30. Auto kiểm nguồn điện mỗi 15 giây và chọn Balanced khi dùng pin. Các mốc chạm, đổi hướng gấp, lăn, bắt đầu kéo, thả và thức dậy được ưu tiên. Đổi cấu hình, độ phân giải, tỉ lệ hoặc mất nội dung buộc gửi lại ảnh. Cửa sổ có thể đổi vị trí bằng nội dung cũ trên Core Animation, UpdateLayeredWindow và X11. Dấu bấm và watchdog hoạt động trước bước vẽ trên Mac và X11.

Khi tốc độ quay của thân hoặc hướng nhìn vượt một vòng mỗi giây, ưu tiên tư thế mới ở từng mẫu. Ở 30 tư thế mỗi giây, đó là ngưỡng 12 độ giữa hai tư thế. Rê theo cung tròn chậm qua trục dọc không tự kích hoạt vẽ thêm.

Sau 6,5 giây đứng yên, bộ vẽ chờ thêm 1,5 giây để tư thế ổn định. Với ảnh tối đa 384 × 384 px, tám lượt vẽ kế tiếp lấy mẫu cách đều một chu kỳ thở. Mỗi khung giữ vùng có nét vẽ ở độ phân giải gốc, gồm viền, bóng và độ trong suốt. Từ chu kỳ sau, ứng dụng xóa vùng đệm đầu ra rồi chép lại các hàng ảnh đã lưu. Mỗi lần vẫn gửi ảnh tới hệ điều hành. Live performance chỉ đếm tư thế mới khi thực sự dựng lại. Ảnh lớn hơn vẫn vẽ trực tiếp để giới hạn bộ nhớ.

Bộ đệm chỉ dùng cho một pet. Đổi thiết lập, màn hình, tỉ lệ, ẩn pet hoặc nhận đầu vào mới sẽ bỏ chu kỳ cũ. Đồng hồ mô phỏng, âm thanh và kiểm tra phục hồi vẫn chạy độc lập. Khi thêm chuyển động ngủ, kiểm tra chu kỳ của nó với `DrawSleepFrame` và khớp nối từ khung cuối về khung đầu.

Trên X11, khi pet đã ngủ và không có tiến trình phục hồi đang hoạt động, `poll_sleeping` chờ trên kết nối X tối đa 16 ms mỗi lần trước khi hỏi vị trí. Chuyển động, thay đổi màn hình, nút, cuộn, phím tắt, yêu cầu vẽ lại hoặc mất compositor trả quyền điều khiển về vòng lặp chính. Nếu không có thay đổi, mô phỏng chỉ cần nhận một mẫu sau khoảng 250 ms. Số tick trong `-duration` là số lần chạy mô phỏng. Khi thay con trỏ, vòng lặp chính vẫn xác nhận dấu và phục hồi ở nhịp thường.

`focus.go` tách trạng thái tạm dừng do người dùng khỏi quy tắc ứng dụng. Chỉ bộ hẹn giờ còn hiệu lực mới được kết thúc lần tạm dừng đó. Khi không bật quy tắc, ứng dụng không tra cứu cửa sổ đang dùng. Tên trong danh sách so khớp toàn bộ, không phân biệt hoa thường. Không lưu tên cửa sổ, nhật ký ứng dụng hoặc tọa độ. Mọi lần tạm ẩn đều hủy thay thế con trỏ.

`POST /performance` dùng cùng khóa phiên và kiểm tra Origin như thiết lập. Khi người dùng mở bảng đo, giao diện hỏi mỗi 2,5 giây. Quyền lấy mẫu tự hết sau 5 giây. Trong mỗi kỳ giữ tối đa 512 mẫu xử lý và 512 khoảng gửi. Frame work tính thời gian xử lý của Go. Active gap lấy mốc sau lệnh cập nhật gốc, bao gồm cả lần chỉ di chuyển cửa sổ. Ngắt chuỗi khi nghỉ, hiện lại hoặc cửa sổ phải vẽ lại. Chỉ hiện p95 từ 20 khoảng, p99 từ 100 khoảng. Trình ghép lớp và màn hình có thể hiển thị ít khung hơn. Với `-duration`, dòng `active submissions` thống kê tối đa 10.000 khoảng gửi đầu tiên. CPU tính từ thời gian người dùng và hệ thống của tiến trình, chia cho thời gian thực. RAM dùng RSS hoặc working set. Không cộng WebView, trình duyệt, bộ ghép lớp hoặc aplay.

## Nhịp hiển thị trên Mac

Khi đang di chuyển, MiuStep bám theo màn hình chứa chuột. Từ macOS 14, ứng dụng dùng `CADisplayLink`, đề nghị tối đa 120 Hz và hạ yêu cầu xuống 60 Hz khi hệ thống bật Low Power Mode. Khi nhịp màn hình ổn định, bộ hẹn giờ dự phòng kiểm tra 16 lần/giây. Nếu mất nhịp, nó chuyển sang 60 Hz. Ventura dùng bộ hẹn giờ 60 Hz.

Khi dùng mũi tên hệ thống, sau 0,7 giây đứng yên ứng dụng tạm ngắt nhịp màn hình và vẽ 24 lần/giây. Khi ngủ sâu sau 6,5 giây, nhịp vẽ là 4 lần/giây nếu đã đăng ký được sự kiện di chuyển. Lúc nghỉ, sự kiện chuột đánh thức ứng dụng mà không cần chờ khung vẽ kế tiếp. Ứng dụng bỏ đăng ký theo dõi di chuyển khi hoạt động trở lại. Tạm ẩn ngừng vẽ, còn bộ hẹn giờ 4 Hz và thông báo trực tiếp để hiện lại.

Khi thay con trỏ, luôn lấy mẫu vị trí và kiểm tra điều kiện phục hồi theo nhịp hoạt động. Chỉ giới hạn số lần vẽ thú cưng. Vùng trong suốt rộng 24 điểm bao quanh hình cho phép dịch chuyển lớp ảnh bên trong cửa sổ. Dấu bấm có cửa sổ riêng, độc lập với vùng này. Đổi cấu hình màn hình sẽ xóa thông tin màn hình đã lưu và trả lại mũi tên hệ thống.

## Phục hồi

Ứng dụng chính phải có phím khẩn cấp và lớp chỉ điểm. Khi người dùng bật thay thế, tiến trình con sở hữu yêu cầu ẩn qua Core Graphics hoặc XFixes. Mất pipe, trễ tín hiệu hoặc thoát sẽ kết thúc yêu cầu. Khi tạm dừng hoặc đổi phím, ứng dụng hủy thay thế. Mac cũng hủy khi nhận thông báo đổi màn hình, chuyển Space hoặc ngủ. Khi không đủ điều kiện, giữ mũi tên và báo trong thiết lập. Không sửa bộ con trỏ hệ thống, không cài daemon thường trú.

Giao diện gửi hai lệnh riêng. `POST /replace` chỉ bật khi nền tảng hỗ trợ, phím khẩn cấp đã sẵn sàng và ứng dụng đang hoạt động. `POST /restore` chỉ hủy yêu cầu ẩn. Lệnh khôi phục vẫn cần khóa phiên và nguồn hợp lệ, chạy được kể cả khi mất phím khẩn cấp. Gửi lại lệnh này sau khi menu hoặc tiến trình bảo vệ đã khôi phục sẽ không bật lại chế độ thay con trỏ. Esc bên trong thiết lập ưu tiên khôi phục, kể cả lúc lệnh bật đang chờ.

Nếu ghi cấu hình lỗi, giữ bản trong bộ nhớ và thử hoàn tác mục đăng nhập vừa đổi. Nếu tệp bị hỏng, lần mở tiếp dùng mặc định. Kiểm tra mục đăng nhập bằng tay nếu quá trình ghi bị ngắt. Nếu không phát được âm, kiểm thiết bị đầu ra và trình phát rồi nghe thử lại. Mèo vẫn chạy khi tắt âm.

## Thêm loài và hành vi

Mã loài ổn định nằm trong `internal/animation/pets.go`. Khi thêm loài, bổ sung bảng màu, hình đầu, đuôi, cách đặt chân và nhịp bước. Nối loài mới vào cuối `config.Library`, giữ nguyên thứ tự các ô trước vì số ô tự tăng theo độ dài danh sách. Cập nhật thẻ thư viện, điều khiển âm thanh và hai menu hệ điều hành. Khi đọc JSON cũ, bộ nạp bắt đầu với giá trị mặc định, giữ lại lựa chọn đã lưu và chỉ điền các trường mới còn thiếu.

## Hướng, bước chân và bề mặt

`heading.go` lọc vận tốc hai chiều, tích lũy chuyển động chậm và bỏ qua rung nhỏ. Góc 0 hướng xuống màn hình. Đầu và thân dùng chung hướng đích. Mô hình lò xo tắt dần tới hạn giữ vận tốc góc giữa hai mẫu, giới hạn tốc độ và độ dẫn của cổ. Đuôi trễ theo trục thân. Khi tự chọn phía, độ lệch ngang thay đổi theo sin của hướng thân. Bước chân dùng vận tốc chuột nên việc đổi bên không tự tạo bước. Khi xét cử chỉ lắc, hành trình dọc lớn giữa hai lần đảo chiều ngang sẽ ngắt chuỗi. Tùy chọn trái hoặc phải chỉ chọn phía đặt thú cưng so với dấu bấm. Hướng nhìn lấy từ chuyển động thực.

`motion.go` theo dõi trạng thái nút. Bấm trái hoặc phải điều khiển từng chân trước, nút giữa điều khiển cả hai. Đầu tiên chân co nhẹ, sau đó dẫm xuống trong khoảng 70 ms tính từ mẫu nhấn. Nhả sớm vẫn hoàn thành nhịp, giữ yên duy trì tiếp xúc. Di chuyển quá 3 đơn vị hiển thị độc lập với DPI từ nơi nhấn sẽ chuyển sang tư thế kéo. Khi kéo, bàn chân trước với tối đa 34 đơn vị mô hình tính từ vai. Nếu đổi hướng kéo ra sau vai, chân thu về dưới ngực rồi vươn ra theo hướng mới. Các mốc này chỉ ảnh hưởng hoạt ảnh. Dấu bấm lấy tọa độ trực tiếp, được vẽ độc lập với độ hiển thị của thú cưng.

`impact.go` dùng đồng hồ riêng, bắt đầu khi chân chạm đất sau khoảng 70 ms và kết thúc sau 290 ms nữa. Kéo hủy phần còn lại. Nhấn hai lần cùng nút trong 360 ms, cách nhau tối đa 4 điểm và không qua thao tác kéo sẽ nhấn mạnh nhịp thứ hai. Đây chỉ là quy ước hoạt ảnh. Hệ điều hành vẫn phân loại và chuyển bấm đúp theo thiết lập của người dùng.

`stride.go` chiếu điểm tiếp đất bằng camera của bộ vẽ. Khi cả hai chân dẫm, dùng trung điểm. Tia và vòng được ghép sau đường viền, chỉ điền phần còn trong suốt và chừa quanh điểm bấm 12 đơn vị trên khung 128. Không tạo cửa sổ phụ. Cờ `NoImpact` mặc định tắt nên cấu hình cũ vẫn thấy hiệu ứng. Tắt dẫm hoặc giảm chuyển động cũng hủy hiệu ứng. Bản xem thử gửi tham số `impact` riêng cho bốn động tác bấm để tải lại đúng ảnh khi đổi thiết lập.

`rest.go` chia khoảng dừng thành nghiêng đầu, lim dim và nằm xuống trước khi ngủ. Khi thức, chuyển trọng tâm về phía trước, duỗi chân và mở miệng. Bộ vẽ và thư viện chia sẻ cùng các trọng số tư thế. Mốc thời gian tương đối trong thư viện được chọn để dễ quan sát. Sự kiện âm thanh thức dậy vẫn đi theo bộ điều khiển đầu vào, không phát trong lúc tua phim.

`locomotion.go` nhận độ dịch chuyển theo điểm logic và thời gian giữa hai mẫu. Hai bộ lọc phản ứng nhanh và chậm giúp phân biệt tăng tốc, chạy đều và hãm đà. Vận tốc góc quyết định độ nghiêng. Mỗi bước giữ cùng một pha khi chuyển dáng. Từ 415 đến 1.065 điểm mỗi giây, nhịp so le dần chuyển thành chạy nước rút. Ở tư thế kéo, vai và chân trước vươn tới dấu bấm còn chân sau tiếp tục đạp. Chỉ trọng số chuyển động chịu giới hạn vận tốc. Tọa độ gốc vẫn đi thẳng tới dấu bấm. Khi giảm chuyển động, các trọng số trở về 0.

`draw.go` đặt vai, hông, đầu và camera trực giao trong không gian ba chiều. `skin.go` tạo khối thân, cổ, đuôi và hoa văn theo tọa độ cục bộ. `stride.go` đặt bốn chân trên mặt đất, tính vị trí khớp và nhịp bước. `head.go` tạo các khối mặt gắn vào hệ trục đầu. `golden.go` chuyên biệt hóa tai, lông ngực, vòng cổ và mõm.

`volume.go` tính giao điểm giữa tia nhìn và khối ellipsoid hoặc khối tạo bởi một hình cầu di chuyển dọc đoạn thẳng có bán kính thay đổi. Mỗi mẫu lưu độ sâu gần nhất, sáng, màu và độ phủ. Kết hợp mềm tại vùng giao ở khớp, ưu tiên mặt trước ở mõm, mũi và chi tiết nhỏ. Tọa độ hình thuộc hệ cục bộ 128 đơn vị. Ở cạnh ảnh 96 px trở xuống, lấy chín mẫu mỗi điểm ảnh. Từ 97 đến 160 px lấy bốn mẫu. Trên Mac, căn tọa độ khung hình theo lưới pixel của màn hình hiện tại, giữ riêng tọa độ dấu bấm. `raster.go` thêm ký hiệu và viền chung sau khi ghép. Bộ đệm được dùng lại giữa các khung. Không yêu cầu Blender, OpenGL hoặc gói mô hình bên ngoài.

Mỗi tư thế đổi hệ trục camera sang hệ trục đầu và hông một lần bằng `axes.relativeTo`. Phép tịnh tiến chỉ áp dụng cho gốc. Từng hàng dùng chung độ cao, từng mẫu chỉ cần tọa độ ngang và độ sâu. Phép kiểm tra `TestLocalScanPlane` đối chiếu với cách chiếu từng điểm qua hệ tọa độ thế giới. Bề mặt trống hoặc bị che hoàn toàn ngoài vùng khớp nhận màu mới trực tiếp. Vùng giao khớp và rìa trong suốt vẫn đi qua phép trộn đầy đủ.

Với ellipsoid, bộ vẽ tính hai biên của hình chiếu trên từng hàng và mở rộng mỗi bên một điểm ảnh trước khi kiểm tra độ phủ. `TestEllipsoidScanlines` so với phép kiểm tra trên toàn ảnh, kể cả khi chi rất mảnh hoặc vắt qua mép ảnh. Mỗi hình khối lấy hàng điểm ảnh qua `scene.scanline` để ghi nhận khoảng có thể chứa mẫu. `resolve` chỉ xử lý các khoảng đó. Bóng đổ cần đọc hàng phía trên nên chỉ xóa sau khi tô xong cả khung, trước khi đổi kích thước. Các nét phẳng cũng cập nhật phạm vi cho bước tạo viền. Khi thêm đường vẽ mới, kiểm tra chuyển cỡ và đổi nhân vật bằng cùng bộ đệm để tránh sót nét.

`expression.go` dùng điểm trên bề mặt nhìn thấy, chuyển về hệ trục của đầu rồi vẽ mí, đồng tử, mống mắt và hai điểm phản sáng. Mỗi loài có vị trí, độ mở, màu và tỉ lệ mắt riêng. Khi chớp mắt, điểm phản sáng thu theo đồng tử và chuyển dần sang nét mí cong. Màu mắt chỉ tác động tới RGB, không thay đổi độ sâu, đường viền hoặc vùng bấm. `skin.go` tính mảng màu mặt Bobtail quanh trục đầu, còn đốm hông đi theo xương chậu. Thay đổi tạo hình cần kiểm cả khi nhìn nghiêng, quay lưng và ngủ. Xem quy trình xuất bảng nhân vật trong [kiểm thử](testing.md).

`roll.go` giữ trục ngang lúc bắt đầu cuộn. Trong 0,8 giây, góc xoay tăng tốc rồi giữ vận tốc trước khi hãm. Bộ dựng thay đổi tư thế đầu, cột sống, tai, đuôi và chân theo từng pha. Vị trí tâm hình nhận cả phép tịnh tiến và xoay. Các trục bán kính chỉ nhận phép xoay. Cuộn dồn chỉ ghi nhớ chiều gần nhất trong 180 ms cuối. Khi giữ nút kéo, lệnh cuộn mới không khởi động cú lăn.

`bones.go` thu các điểm tại nơi tạo thân, chi, tai và đuôi. Giữ cùng hệ tọa độ và phép chiếu trong suốt khung hình. Lớp xương chỉ bật khi xem thử, gồm các mốc hình học và điểm điều khiển. Khi chạy trên desktop, bộ vẽ bỏ qua việc thu điểm.

`studio.go` tạo ảnh ghép cho WebView. Mỗi hoạt ảnh dùng 60 ô 384 px, 120 ô 320 px hoặc 240 ô 256 px. Mỗi trục ảnh ghép tối đa 4.096 px. Cảnh lăn lấy 120 mẫu mỗi giây, các cảnh khác 60. Canvas chọn khung theo đồng hồ trình duyệt và vẽ đúng kích thước ô nguồn. Khi dừng 32 ms, giao diện yêu cầu một ảnh riêng ở 768 px cho khung đang xem. Hủy yêu cầu khi tua, đổi cảnh, phát lại hoặc thoát. Máy chủ chỉ dựng một ảnh cùng lúc và kiểm hủy ở ranh giới khung. Tốc độ hiển thị thực còn tùy hệ điều hành và màn hình.

`-demo` đưa cùng một đường tròn qua năm bộ điều khiển, cố định tâm hiển thị để so sánh, rồi phóng to Bobtail và Golden khi quay vòng và bấm. Dùng `-follow-demo golden` với quy trình trong `demo.sh` để ghi lại một đường đi mô phỏng, gồm di chuyển, bấm, kéo, cuộn, lắc, ngủ và thức. Tọa độ trong đoạn phim được lập trình sẵn. Thao tác người dùng không bị ghi lại.

`pace.go` mô phỏng một đường đi qua `Animator.Update` ở 120 Hz. Mỗi lần dựng mục Rê và kéo, `studio.go` lấy một trong mỗi hai khung. Lệnh `-speed-demo` dùng cùng bộ mẫu để so Bobtail và Golden ở 1× và 0,5×. Phim có dấu tại điểm đầu vào. Cửa sổ xem thử giữ thú cưng ở giữa để dễ xem tư thế.

## Giao diện và ngôn ngữ

Các tệp trong `internal/ui` được nhúng vào chương trình. `index.html` tải bốn script theo thứ tự. `app.js` cung cấp các hàm dùng chung cho DOM, bản dịch, biểu tượng và API cục bộ. `motion.js` điều khiển khung xem thử, hướng và các khớp. `samples.js` phát mẫu PCM qua Web Audio trong thao tác bấm. `settings.js` nối các nút với thiết lập, chọn pet và lưu thay đổi. Khi thêm một nhãn, viết bản tiếng Anh làm mặc định và thêm bản dịch vào `vi.json`. Chạy kiểm thử trong `internal/ui` để phát hiện nhãn bị thiếu. Giao diện dùng phông hệ thống và không tải phông qua mạng.

Âm thanh tương tác là tùy chọn. Phản hồi lúc kéo dựa trên nút và quãng đường chuột di chuyển. Khi thả nút, ứng dụng không biết thao tác thả có thành công hay không. Chỉ bộ thử GTK trong `tests/file_drag.py` tạo và đọc tệp thử.

## Quan sát pet từ màn hình chính

Thanh Pet size và phần Appearance lưu cùng một giá trị Size. Cỡ thật trên màn hình tính theo đơn vị logic của hệ điều hành. Phóng to và xoay là trạng thái cục bộ của cửa sổ, không đổi vị trí bấm, cấu hình hoặc hướng đi của pet ngoài màn hình.

Khi chọn pet, giao diện giữ ảnh tĩnh 960 px với kênh alpha, dùng một bộ đệm chung cho đầu vào BGRA và đầu ra NRGBA. Kéo ngang trên đĩa xoay máy quay. Chỉ một ảnh nháp 640 px được dựng tại một thời điểm. Khi thả, màn chính lấy lại ảnh 960 px, màn xem động tác lấy ảnh 768 px. Đổi hướng khi đã dừng chỉ cần một ảnh. Chọn phát để dựng chuỗi từ tư thế đã dừng. Máy chủ tuần tự hóa việc dựng và thu hồi bộ đệm sau bốn giây nghỉ.

Khi giảm chuyển động, hình tĩnh dùng lại được nếu cấu hình, màu, phía quay mặt và số pixel vẫn giữ nguyên. Tọa độ, đầu vào và tín hiệu giám sát phục hồi vẫn cập nhật. Lúc nghỉ, giới hạn số lần vẽ lại ở 24 lần mỗi giây và khoảng 4 lần mỗi giây sau khi ngủ. Thao tác mới đưa bộ vẽ trở lại nhịp hoạt động.

Máy chủ dựng từng hàng ô vào một vùng NRGBA dùng lại. `strip.go` nén lần lượt các dòng RGBA 8 bit vào một luồng zlib, chia thành các khối IDAT của cùng một PNG. Hàng ô chiếm tối đa 5,625 MiB. Trình duyệt vẫn giải mã cả ảnh ghép. Máy chủ kiểm tra hủy trước mỗi khung và từng dòng nén. Khi ghi lỗi, dừng dựng và tách kết nối khỏi bộ đệm. Yêu cầu kế tiếp đặt lại luồng nén. Sau bốn giây rảnh, bỏ tham chiếu và yêu cầu Go thu hồi bộ đệm lớn. `TestPreviewStrips` kiểm ô ở hai phía ranh giới hàng. `TestPreviewRecovery` kiểm dùng lại sau lỗi ghi.

## Chiến binh và âm thanh

`storm.go` dùng cùng máy quay và bộ đệm độ sâu. Vai, khuỷu và tay tạo thành chuỗi riêng ở mỗi bên. `weapons.go` dựng lưỡi rìu cong theo mặt tam giác và tính quỹ đạo chém khác với cú đập búa. Ánh chớp bám theo từng vũ khí qua phép chiếu và tuân theo tùy chọn giảm chuyển động. `helmet.go` dựng mũ, màu giáp và áo choàng. Khi đi chậm, bốn chân của chó và mèo lệch pha. Khi chạy, chúng chuyển dần về nhịp đôi và sải dài.

Các yêu cầu nghe thử dùng POST có kiểm tra nguồn và khóa phiên như thiết lập. Mỗi mẫu WAV được tạo trong bộ nhớ. Bộ phát ngoài màn hình và Web Audio sử dụng chung mã tổng hợp, với lịch phát độc lập. Bước chân chỉ phát khi qua một chu kỳ và cách lần trước hơn 420 ms.

Bộ phát giữ tối đa bốn đoạn PCM vừa dùng, mỗi âm một mức âm lượng. Khớp đúng tên và âm lượng mới được phát lại dữ liệu cũ. Khi đổi mức, đoạn mới thay đoạn cũ sau khi tổng hợp. Mẫu nghe thử luôn là bản riêng. `Silence` bỏ cả bộ nhớ đệm, kể cả khi tác vụ tạo mẫu chưa kịp kết thúc. Các đoạn đã chuyển cho hệ điều hành vẫn phải sống đến khi phát hoặc hủy xong.

Trong `lightning.go`, vị trí đầu vũ khí đã qua phép chiếu làm gốc cho vệt chém, sét và vòng xung kích. Tắt hiệu ứng hoặc giảm chuyển động sẽ bỏ qua bước này. Tiếng gọi của pet có thể ngắt tiếng ngủ hoặc bước chân. Bộ phát chỉ giữ một yêu cầu đang chờ, chờ trình phát trước kết thúc rồi mới phát tiếng mới. Tắt âm xóa cả yêu cầu đang chờ. Các mẫu nghe thử dùng cùng danh mục thời lượng với bộ phát tự động.

## Touchpad Windows và điểm bấm

Trên Windows, luồng riêng xử lý [LowLevelMouseProc](https://learn.microsoft.com/en-us/windows/win32/winmsg/lowlevelmouseproc) rồi chuyển tiếp ngay. Khi bấm, ứng dụng ghép cờ nút với tọa độ màn hình có dấu từ [MSLLHOOKSTRUCT](https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-msllhookstruct). Một lần trao đổi nguyên tử lấy cả hai cho khung bắt đầu nhịp dẫm. Khung sau lấy lại vị trí hiện tại để theo thao tác kéo. Nhiều nút nhấn trong cùng khung dùng chung điểm nhấn cuối. Khi chỉ có Raw Input, ứng dụng dùng vị trí hiện tại và có thể lệch nếu tay vừa di chuyển. Cuộn chỉ giữ độ cuộn khác 0 gần nhất. Không đọc bàn phím, lưu đường đi hoặc chặn thao tác. WM_INPUT và trạng thái nút vật lý vẫn hoạt động khi không đăng ký được bộ quan sát. Cử chỉ riêng của từng ứng dụng có thể không tạo sự kiện chuột.

Ứng dụng dùng [GetDpiForWindow](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getdpiforwindow) khi có. Các phiên bản Windows 10 cũ hơn dùng [LOGPIXELSX](https://learn.microsoft.com/en-us/windows/win32/api/wingdi/nf-wingdi-getdevicecaps) chung cho cả hệ thống. Khi nhận [TaskbarCreated](https://learn.microsoft.com/en-us/windows/win32/shell/taskbar), MiuStep đăng ký lại biểu tượng khay để có thể mở thiết lập hoặc thoát sau khi Explorer khởi động lại.

Bộ điều khiển giữ điểm nhấn ban đầu đến khi hoàn tất cú chạm. Để chân vươn đúng chỗ, bộ vẽ chiếu ngược tọa độ màn hình qua camera và dịch vai theo khoảng cách còn lại. Khi kéo, chân trở lại chuyển động giữ vật. Dấu con trỏ luôn đi theo mẫu hiện tại.
