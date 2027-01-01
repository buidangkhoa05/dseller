// Mockup i18n: Vietnamese is written in the HTML; English is looked up by that text.
// The real app should use message keys (for example next-intl).
// Product names and seller-written listing text are shop data, so they are not translated.
(() => {
  const q = new URLSearchParams(location.search).get("lang");
  let lang = q === "en" || q === "vi" ? q : "vi";
  try { if (q) localStorage.setItem("ds-lang", lang); else lang = localStorage.getItem("ds-lang") || "vi"; } catch {}
  const set = (l) => {
    try { localStorage.setItem("ds-lang", l); } catch {}
    const u = new URL(location.href); u.searchParams.set("lang", l); location.replace(u);
  };
  window.I18N = { lang, set };
  document.documentElement.lang = lang;
  if (lang === "vi") return;

  const EN = `
Kết nối gian hàng|Connect shops
Cho phép DSeller đăng và cập nhật sản phẩm thay bạn (giai đoạn 3)|Let DSeller publish and update products for you (phase 3)
Đã kết nối|Connected
Quyền hết hạn sau 5 ngày|Access expires in 5 days
Đã gia hạn quyền (mô phỏng)|Access renewed (simulated)
Gia hạn|Renew
Ngắt kết nối|Disconnect
Chưa kết nối|Not connected
Bạn sẽ được chuyển sang Shopee để đăng nhập và đồng ý. DSeller không nhìn thấy mật khẩu.|You will go to Shopee to sign in and agree. DSeller never sees your password.
Kết nối Shopee|Connect Shopee
Sắp có|Coming soon
Trong lúc chờ, bạn vẫn dùng được file Excel.|Until then you can still use Excel files.
Đã ghi nhận, sẽ báo khi có (mô phỏng)|Noted, we will tell you (simulated)
Báo cho tôi khi có|Notify me
DSeller sẽ được phép:|DSeller will be allowed to:
Xem và đăng sản phẩm|View and publish products
Cập nhật giá và tồn kho|Update prices and stock
DSeller không xin quyền xem đơn hàng hay thông tin người mua.|DSeller does not ask to see orders or buyer details.
Hủy|Cancel
Đã mở trang ủy quyền (mô phỏng)|Authorisation page opened (simulated)
Tiếp tục đến Shopee|Continue to Shopee
Ngắt kết nối TikTok Shop?|Disconnect TikTok Shop?
Sản phẩm đã đăng vẫn còn trên sàn. DSeller sẽ không cập nhật được nữa cho đến khi bạn kết nối lại.|Published products stay on the marketplace. DSeller cannot update them until you reconnect.
Giữ kết nối|Stay connected
Đã ngắt kết nối (mô phỏng)|Disconnected (simulated)
Kiểm lỗi|Checks
Kiểm lỗi trước khi đăng|Pre-publish checks
Lần kiểm gần nhất: hôm nay 09:30 · 48 sản phẩm|Last check: today 09:30 · 48 products
Đã kiểm lại 48 sản phẩm (mô phỏng)|Rechecked 48 products (simulated)
Kiểm lại|Check again
Xuất sản phẩm không bị chặn|Export unblocked products
Quy tắc trong mockup là ví dụ. Quy tắc thật phải lấy từ mẫu đăng hàng loạt hiện hành của từng sàn.|Rules in this mockup are examples. Real rules must come from each marketplace's current bulk template.
7 vấn đề theo mức độ|7 issues by severity
Cách xem lỗi|Issue view
Theo loại lỗi|By issue type
Từng lỗi|Every issue
Chặn đăng|Blocks publishing
Thiếu số công bố mỹ phẩm|Missing cosmetic declaration number
2 lỗi · 1 sản phẩm · Shopee, TikTok Shop|2 errors · 1 product · Shopee, TikTok Shop
Chọn phiếu công bố đã lưu, áp dụng cho cả hai sàn.|Pick a saved declaration. It applies to both marketplaces.
Nhập số công bố|Enter the number
Từ ngữ quảng cáo rủi ro: “trị thâm”|Risky advertising wording: “trị thâm”
1 lỗi · 1 sản phẩm · TikTok Shop|1 error · 1 product · TikTok Shop
Đổi thành “làm đều màu da”.|Change it to “làm đều màu da” (evens skin tone).
Đã sửa tên trên TikTok Shop (mô phỏng)|TikTok Shop name fixed (simulated)
Sửa nhanh 1 sản phẩm|Quick fix 1 product
Ảnh bìa quá nhỏ|Cover image too small
Dùng ảnh vuông lớn hơn.|Use a larger square image.
Đổi ảnh|Change image
Cảnh báo|Warning
Giá bán thấp hơn giá hòa vốn|Price below break-even
2 cảnh báo · 1 sản phẩm · Shopee, TikTok Shop|2 warnings · 1 product · Shopee, TikTok Shop
Tăng giá tối thiểu bằng giá hòa vốn.|Raise the price to at least break-even.
Tính lại giá|Recalculate price
Giấy tờ sắp hết hạn|Documents expiring soon
1 cảnh báo · 1 sản phẩm · Shopee|1 warning · 1 product · Shopee
Tải phiếu mới trước khi hết hạn.|Upload a new document before it expires.
Danh sách lỗi|Issue list
Lọc lỗi|Filter issues
Tất cả (7)|All (7)
Chỉ lỗi chặn đăng|Blocking only
Tìm trong danh sách lỗi|Search issues
Tìm sản phẩm|Search products
Mức|Severity
Sản phẩm|Products
Chọn sản phẩm|Choose product
Sàn|Marketplace
Vấn đề và cách sửa|Issue and fix
Thao tác|Actions
Thiếu số công bố mỹ phẩm.|Missing declaration number.
Chọn phiếu công bố đã lưu hoặc nhập số.|Pick a saved document or type the number.
Sửa|Fix
Từ “trị thâm” trong tên.|“trị thâm” in the name.
Sửa nhanh|Quick fix
Ảnh bìa 450×450 quá nhỏ.|Cover 450×450 is too small.
Xem giá|View price
Phiếu công bố hết hạn sau 12 ngày.|Declaration expires in 12 days.
Không có lỗi nào khớp bộ lọc|No issues match this filter
Tổng quan|Overview
Việc cần làm trước khi đăng bán|What to do before you list
Nhập từ Excel|Import from Excel
Thêm sản phẩm|Add product
Tóm tắt thông minh hôm nay|Today's smart summary
Bạn có thể xuất 44 sản phẩm lên Shopee ngay. Sửa 2 sản phẩm để mở khóa phần bị chặn, và tăng giá 1 SKU đang lỗ.|You can export 44 products to Shopee now. Fix 2 products to unblock the rest, and raise the price of 1 SKU that loses money.
1. Bổ sung số công bố cho Serum Vitamin C|1. Add the declaration number for Serum Vitamin C
Mở khóa 1 sản phẩm trên Shopee, 1 lỗi trên TikTok Shop|Unblocks 1 product on Shopee and clears 1 error on TikTok Shop
2. Tăng giá Kem chống nắng lên 153.000₫|2. Raise the sunscreen price to 153.000₫
Đang lỗ mỗi sản phẩm bán ra trên Shopee|Every sale on Shopee currently loses money
3. Gia hạn phiếu công bố Toner hoa cúc|3. Renew the chamomile toner declaration
Còn 12 ngày|12 days left
126 phân loại (SKU)|126 variations (SKUs)
Lỗi chặn đăng|Blocking errors
trên 2 sản phẩm, thêm 3 cảnh báo|on 2 products, plus 3 warnings
SKU bán dưới giá hòa vốn|SKUs below break-even
Kem chống nắng, cả hai sàn|Sunscreen, both marketplaces
trong 30 ngày tới|in the next 30 days
Sẵn sàng đăng|Ready to list
Xuất file đăng bán|Export listing files
Lãi mỗi sản phẩm trên Shopee|Profit per item on Shopee
Xem chi tiết|Details
Giấy tờ|Documents
Giấy tờ sản phẩm|Product documents
Lưu một lần, dùng cho mọi sàn, được nhắc trước khi hết hạn|Save once, use on every marketplace, get reminded before expiry
Thêm giấy tờ|Add document
DSeller chỉ nhắc và cảnh báo, không xác nhận giấy tờ đúng quy định pháp luật.|DSeller only reminds and warns. It does not confirm that a document is legally valid.
Danh sách giấy tờ|Document list
Hết hạn|Expires
Tình trạng|Status
Phiếu công bố mỹ phẩm|Cosmetic declaration
Cập nhật|Update
Giấy ủy quyền thương hiệu|Brand authorisation
12 sản phẩm Mộc|12 Mộc products
Còn 27 ngày|27 days left
Còn hạn|Valid
Xem file chưa hoạt động trong mockup|File preview is not in this mockup
Xem|View
Chưa có|None
Thiếu|Missing
Bổ sung|Add
Đã lưu giấy tờ (mô phỏng)|Document saved (simulated)
Loại giấy tờ|Document type
Giấy xác nhận quảng cáo|Advertising approval
Số giấy tờ|Document number
Ngày hết hạn|Expiry date
File scan (PDF, ảnh)|Scan (PDF or image)
Đóng|Close
Lưu|Save
Xuất file|Export
Tải file lên Seller Center của từng sàn|Upload the files to each marketplace's Seller Center
Đã tạo file (mô phỏng). Xem trong Lịch sử xuất.|Files created (simulated). See Export history.
Chọn sàn|Marketplaces
Xuất 44 sản phẩm (2 có cảnh báo). Bỏ qua 1 bị chặn và 3 nháp|Exports 44 products (2 with warnings). Skips 1 blocked and 3 drafts
Xuất 43 sản phẩm (1 có cảnh báo). Bỏ qua 2 bị chặn và 3 nháp|Exports 43 products (1 with warnings). Skips 2 blocked and 3 drafts
Hãy chọn ít nhất một sàn.|Choose at least one marketplace.
Tất cả sản phẩm không bị chặn|All unblocked products
Chỉ sản phẩm đã chọn|Selected products only
Sản phẩm mới từ lần xuất trước|New since last export
Không xuất sản phẩm đang bán lỗ|Leave out products that lose money
Lỗi chặn đăng và sản phẩm nháp luôn bị bỏ qua. Cảnh báo vẫn được xuất.|Blocked products and drafts are always skipped. Products with warnings are exported.
Tạo file|Create files
Xem sản phẩm bị bỏ qua|See skipped products
Kết quả từ file lỗi của Shopee (ví dụ)|Result from Shopee's error file (example)
Sàn từ chối 2 trên 44 sản phẩm. DSeller đã dịch lỗi sang việc cần làm.|The marketplace rejected 2 of 44 products. DSeller turned its errors into tasks.
Sàn báo: thiếu thuộc tính “Xuất xứ”|Marketplace says: attribute “Origin” is missing
Sàn báo: ngành hàng không còn hợp lệ|Marketplace says: category is no longer valid
Chọn lại ngành|Pick category
Đã tạo file chỉ gồm 2 sản phẩm đã sửa (mô phỏng)|Created a file with only the 2 fixed products (simulated)
Xuất lại 2 sản phẩm này|Export these 2 again
Lịch sử xuất|Export history
Thời gian|Time
Tải|Download
Đang tải file (mô phỏng)|Downloading (simulated)
Tải lại|Download again
Sau khi tải file|After downloading
Mở Seller Center của sàn.|Open the marketplace's Seller Center.
Vào mục đăng sản phẩm hàng loạt.|Go to bulk product upload.
Tải file lên và chờ sàn xử lý.|Upload the file and wait.
Nếu sàn báo lỗi, tải file lỗi về DSeller để biết cách sửa.|If it reports errors, load the error file into DSeller to see how to fix them.
Tải file lỗi của sàn|Load marketplace error file
Dùng file của bạn hoặc file xuất từ Shopee, TikTok Shop|Use your own file or one exported from Shopee or TikTok Shop
Tải file|Upload
Ghép cột|Match columns
Kết quả|Result
Chọn file|Choose a file
Chọn file .xlsx hoặc .csv|Choose an .xlsx or .csv file
Tối đa 10 MB, 2.000 dòng|Up to 10 MB, 2,000 rows
Tải file mẫu chưa hoạt động trong mockup|Template download is not in this mockup
Tải file mẫu|Download template
Dùng file ví dụ và tiếp tục|Use the sample file
kho-moc-beauty.xlsx · 132 dòng|kho-moc-beauty.xlsx · 132 rows
Kiểm tra lại các cột đã tự ghép|Check the automatic matches
Cột trong file|Column in file
Dữ liệu ví dụ|Sample
Ghép với trường|Matches field
Trạng thái|Status
Ghép cột Tên hàng|Match column Tên hàng
Tên sản phẩm|Product name
Bỏ qua|Skip
Ghép cột Mã|Match column Mã
Ghép cột Giá nhập|Match column Giá nhập
Giá vốn|Cost
Ghép cột Giá bán|Match column Giá bán
Giá bán chung|Selling price
Ghép cột SL|Match column SL
Tồn kho|Stock
Ghép cột TL|Match column TL
Chọn trường…|Choose a field…
Cân nặng (kg)|Weight (kg)
Cân nặng (gram)|Weight (grams)
Còn cột chưa ghép. Hãy chọn trường hoặc chọn “Bỏ qua”.|Some columns are unmatched. Choose a field or “Skip”.
Nhớ cách ghép này cho lần nhập sau|Remember these matches next time
3 dòng cần sửa|3 rows need fixing
Sửa ngay tại đây, hoặc để trống để bỏ qua|Fix here, or leave empty to skip
Dòng|Row
Vấn đề|Problem
Giá trị mới|New value
Thiếu SKU|Missing SKU
SKU cho dòng 14|SKU for row 14
Ví dụ: TN-HC100|For example: TN-HC100
Giá vốn đang là chữ “liên hệ”|Cost is the text “liên hệ”
Giá vốn cho dòng 57|Cost for row 57
Trùng SKU SON-KL-03|Duplicate SKU SON-KL-03
SKU mới cho dòng 88|New SKU for row 88
Ví dụ: SON-KL-09|For example: SON-KL-09
Quay lại|Back
Nhập dữ liệu|Import
Đã nhập 129 dòng|Imported 129 rows
thành 47 sản phẩm. 3 dòng chưa nhập được.|into 47 products. 3 rows were not imported.
Dòng chưa nhập|Rows not imported
Đã tải file lỗi (mô phỏng)|Error file downloaded (simulated)
Tải file lỗi|Download errors
Lý do|Reason
Cách sửa|How to fix
Điền mã riêng cho dòng này|Give this row its own code
Giá vốn là chữ “liên hệ”|Cost is the text “liên hệ”
Chỉ nhập số|Numbers only
Đổi mã hoặc xóa dòng trùng|Change the code or delete the duplicate
Nhập file khác|Import another file
Kiểm lỗi sản phẩm vừa nhập|Check the imported products
danh sách màn hình|screen list
DSeller: toàn bộ màn hình mockup|DSeller: all mockup screens
Dữ liệu, mức phí và quy tắc sàn chỉ là minh họa. Không có gì được lưu lại.|Data, fees and rules are illustrative. Nothing is saved.
Giai đoạn 1: kiểm tra và xuất file|Phase 1: check and export
Việc cần làm hôm nay|Today's tasks
Tải file, ghép cột, xem kết quả|Upload, match, review
Tìm, lọc, chọn hàng loạt|Search, filter, bulk select
Sửa sản phẩm|Edit product
Thông tin, phân loại, giá theo sàn|Details, variations, per-marketplace price
Lỗi theo sàn và cách sửa|Errors by marketplace and fixes
Tính giá|Pricing
Giá tối thiểu để có lãi, bảng phí|Minimum profitable price, fee table
File đăng hàng loạt cho từng sàn|Bulk upload files
Giai đoạn 2: AI và thu phí|Phase 2: AI and paid plans
Đăng nhập, đăng ký|Sign in, sign up
Vào hệ thống|Enter the app
Gợi ý AI|AI suggestions
Nút “Gợi ý AI” trong Sửa sản phẩm|The “AI suggestions” button in Edit product
Hồ sơ và nhắc hết hạn|Files and expiry reminders
Gói cước|Plans
Gói dùng và hạn mức|Plan and limits
Giai đoạn 3 và 4: API và mở rộng|Phases 3 and 4: API and growth
Ủy quyền Shopee, TikTok Shop|Authorise Shopee, TikTok Shop
Trạng thái đăng|Publishing status
Đang duyệt, lỗi, thử lại|In review, failed, retry
Lãi theo SKU|Profit by SKU
SKU nào đang lỗ|Which SKUs lose money
Cài đặt|Settings
Shop và thành viên|Shop and members
Đăng nhập|Sign in
Đăng nhập hoặc đăng ký|Sign in or sign up
Đăng ký|Sign up
Chào bạn quay lại|Welcome back
Mật khẩu|Password
Đã gửi liên kết đặt lại mật khẩu (mô phỏng)|Reset link sent (simulated)
Quên mật khẩu?|Forgot password?
Tạo tài khoản miễn phí|Create a free account
Tên shop|Shop name
Ít nhất 8 ký tự|At least 8 characters
Tạo tài khoản|Create account
Bạn đang dùng gói Miễn phí. Giá trong mockup chỉ để minh họa.|You are on the Free plan. Prices are illustrative.
Đã dùng tháng này|Used this month
Đã dùng 48 trên 50 sản phẩm|48 of 50 products used
Lượt gợi ý AI|AI suggestions
Đã dùng 4 trên 50 lượt AI|4 of 50 AI uses
Miễn phí|Free
50 sản phẩm|50 products
Kiểm lỗi và tính giá|Checks and pricing
50 lượt AI|50 AI uses
Gói hiện tại|Current plan
Phù hợp với bạn|Fits you
/ tháng|/ month
1.000 sản phẩm|1,000 products
Nhắc hạn giấy tờ|Document reminders
500 lượt AI|500 AI uses
Nâng lên gói Shop|Upgrade to Shop
Nhiều shop|Multi-shop
5.000 sản phẩm|5,000 products
5 gian hàng, 5 thành viên|5 shops, 5 members
2.000 lượt AI|2,000 AI uses
Chọn gói Nhiều shop|Choose Multi-shop
Thanh toán bằng chuyển khoản QR|Pay by QR bank transfer
Mockup không hiển thị mã thật và không thu tiền.|No real code is shown and nothing is charged.
Vị trí mã QR|QR code goes here
Tính giá bán|Price calculator
Giá thấp nhất để đạt mức lãi bạn muốn|The lowest price that reaches your margin
Mức phí dưới đây là số minh họa. Hãy nhập đúng phí trong hợp đồng của shop bạn.|These fees are illustrative. Enter the fees from your own contract.
Chi phí cho một sản phẩm|Cost per item
Giá vốn (₫)|Cost (₫)
Đóng gói (₫)|Packaging (₫)
Lãi mong muốn (%)|Target margin (%)
Bảng phí|Fee table
Đã lưu bảng phí (mô phỏng)|Fee table saved (simulated)
Lưu bảng phí|Save fees
Khoản phí|Fee
Phí cố định / hoa hồng (%)|Commission (%)
Hoa hồng Shopee (%)|Shopee commission (%)
Hoa hồng TikTok Shop (%)|TikTok Shop commission (%)
Phí thanh toán (%)|Payment fee (%)
Phí thanh toán Shopee (%)|Shopee payment fee (%)
Phí thanh toán TikTok Shop (%)|TikTok Shop payment fee (%)
Thuế khấu trừ (%)|Withheld tax (%)
Thuế Shopee (%)|Shopee tax (%)
Thuế TikTok Shop (%)|TikTok Shop tax (%)
Phí mỗi đơn (₫)|Fee per order (₫)
Phí mỗi đơn Shopee (đồng)|Shopee fee per order (dong)
Phí mỗi đơn TikTok Shop (đồng)|TikTok Shop fee per order (dong)
Shopee: giá tối thiểu để đạt lãi|Shopee: minimum price for your margin
TikTok Shop: giá tối thiểu để đạt lãi|TikTok Shop: minimum price for your margin
Áp dụng hai giá này|Apply both prices
← Danh sách sản phẩm|← Product list
Đã lưu sản phẩm (mô phỏng)|Product saved (simulated)
Chưa lưu|Unsaved
Phần thông tin sản phẩm|Product sections
Thông tin|Details
Phân loại và giá|Variations and price
Theo từng sàn|Per marketplace
Tên gốc. Có thể đặt tên riêng cho từng sàn.|Master name. Each marketplace can have its own.
Thương hiệu|Brand
Mã SKU gốc|Master SKU
Mô tả|Description
Thuộc tính ngành hàng|Category attributes
Điền gợi ý|Fill suggestions
Loại da|Skin type
Chưa chọn|Not chosen
Mọi loại da|All skin types
Da dầu|Oily
Da khô|Dry
Xuất xứ|Origin
Việt Nam|Vietnam
Hàn Quốc|South Korea
Khác|Other
Hạn sử dụng (tháng)|Shelf life (months)
Hình ảnh|Images
Ảnh bìa|Cover
Ảnh 2|Image 2
Ảnh 3|Image 3
Chọn ảnh chưa hoạt động trong mockup|Image picker is not in this mockup
Thêm ảnh|Add image
Đóng gói|Package
Dài (cm)|Length (cm)
Rộng (cm)|Width (cm)
Cao (cm)|Height (cm)
Phân loại: Dung tích|Variation: Volume
Thêm phân loại chưa hoạt động trong mockup|Adding variations is not in this mockup
Thêm|Add
Giá Shopee (₫)|Shopee price (₫)
Giá TikTok (₫)|TikTok price (₫)
Áp dụng cho tất cả|Apply to all
Phân loại|Variations
Tồn|Stock
Xóa|Remove
Tầng phân loại 2 và 3|Variation tiers 2 and 3
Thêm tầng phân loại chưa hoạt động trong mockup|Adding a tier is not in this mockup
Thêm tầng|Add tier
Shopee thường cho 2 tầng, TikTok Shop cho 3. Nếu có tầng thứ 3, DSeller sẽ đề xuất gộp vào tầng 2 khi xuất cho Shopee để bạn duyệt.|Shopee normally allows 2 tiers, TikTok Shop 3. With a third tier, DSeller suggests merging it into tier 2 for Shopee, for you to approve.
Dùng chung cho các sàn|Shared by all marketplaces
Số công bố mỹ phẩm|Cosmetic declaration number
Ví dụ: 1234/24/CBMP-HN|For example: 1234/24/CBMP-HN
Thiếu số công bố. Bắt buộc trên Shopee và TikTok Shop.|Declaration number is missing. Required on Shopee and TikTok Shop.
Bắt buộc với ngành này.|Required for this category.
Chọn từ giấy tờ đã lưu|Pick from saved documents
Tên trên Shopee|Name on Shopee
Ngành hàng|Category
Sắc đẹp › Chăm sóc da mặt › Serum|Beauty › Facial care › Serum
Sắc đẹp › Chăm sóc da mặt › Kem dưỡng|Beauty › Facial care › Moisturiser
Tên trên TikTok Shop|Name on TikTok Shop
“trị thâm” có thể bị coi là quảng cáo công dụng điều trị. Gợi ý: “làm đều màu da”.|“trị thâm” may count as a medical claim. Suggestion: “làm đều màu da” (evens skin tone).
Dùng tên gợi ý|Use suggested name
Làm đẹp › Chăm sóc da › Serum và tinh chất|Beauty › Skincare › Serum and essence
Giá tối thiểu để không lỗ|Break-even price
30ml trên Shopee|30ml on Shopee
30ml trên TikTok|30ml on TikTok
15ml trên Shopee|15ml on Shopee
15ml trên TikTok|15ml on TikTok
Theo bảng phí minh họa.|Based on the sample fee table.
Xem cách tính|See how it is calculated
Xem lại trước khi dùng. Không có gì thay đổi cho đến khi bạn bấm “Dùng gợi ý”.|Review first. Nothing changes until you press “Use suggestions”.
Thuộc tính “Loại da”|Attribute “Skin type”
Mô tả ngắn hơn|Shorter description
Còn 46 / 50 lượt AI tháng này.|46 / 50 AI uses left this month.
Đã áp dụng gợi ý (mô phỏng)|Suggestions applied (simulated)
Dùng gợi ý|Use suggestions
Bản gốc dùng chung cho mọi sàn|One master copy for every marketplace
Danh sách sản phẩm|Product list
Lọc theo trạng thái|Filter by status
Tất cả|All
Sẵn sàng|Ready
Bị chặn|Blocked
Nháp|Draft
Tìm theo tên hoặc SKU|Search by name or SKU
Tìm tên hoặc SKU|Search name or SKU
Chọn tất cả|Select all
Đã chọn|Selected
Đổi giá hàng loạt|Change prices in bulk
Giá Shopee|Shopee price
Giá TikTok|TikTok price
Chọn Serum Vitamin C|Select Serum Vitamin C
Chọn Son kem lì|Select matte lipstick
Chọn Toner hoa cúc|Select chamomile toner
Chọn Kem chống nắng|Select sunscreen
Giá lỗ|Loses money
Chọn Sữa rửa mặt|Select face wash
Chọn Mặt nạ đất sét|Select clay mask
Chưa đặt|Not set
Không có sản phẩm phù hợp|No matching products
Thử từ khóa khác hoặc chọn “Tất cả”.|Try another word or choose “All”.
Hiển thị 6 trong 48 sản phẩm|Showing 6 of 48 products
Trước|Previous
Trang 2 chưa có trong mockup|Page 2 is not in this mockup
Sau|Next
Cách đổi|Method
Đặt bằng giá tối thiểu + lãi mong muốn|Minimum price + target margin
Tăng theo phần trăm|Raise by percentage
Cộng thêm số tiền|Add an amount
Đã cập nhật giá (mô phỏng)|Prices updated (simulated)
Áp dụng|Apply
Theo dõi từng lần đăng và cập nhật (giai đoạn 3)|Track every publish and update (phase 3)
Đăng sản phẩm|Publish products
Lịch sử đăng|Publish history
Thất bại|Failed
Đang chờ|Pending
Thành công|Succeeded
Việc|Task
Chi tiết|Details
Đăng mới|New listing
Sàn từ chối: ảnh bìa quá nhỏ|Rejected: cover image too small
Sửa ảnh|Fix image
Đã xếp hàng đăng lại (mô phỏng)|Queued again (simulated)
Thử lại|Retry
Sàn đang duyệt|In review
Gửi lúc 09:12|Sent at 09:12
Cập nhật giá|Price update
Trong hàng đợi|Queued
Vị trí thứ 2|Position 2
Đã hoàn tác về 139.000₫ (mô phỏng)|Reverted to 139.000₫ (simulated)
Hoàn tác|Undo
Không có lần đăng nào ở trạng thái này|Nothing in this status
12 sản phẩm đã sạch lỗi và chưa có trên sàn.|12 products have no errors and are not listed yet.
Shopee (chưa kết nối)|Shopee (not connected)
Đã đưa 12 sản phẩm vào hàng đợi (mô phỏng)|12 products queued (simulated)
Đăng 12 sản phẩm|Publish 12 products
Lãi ước tính trên mỗi sản phẩm bán ra, theo giá hiện tại (giai đoạn 4)|Estimated profit per item sold, at current prices (phase 4)
Lãi mỗi sản phẩm, xếp từ thấp đến cao|Profit per item, lowest first
Lãi trên Shopee|Profit on Shopee
Lãi / sản phẩm|Profit / item
Đánh giá|Rating
Đang lỗ|Losing
Lãi mỏng|Thin margin
Tốt|Good
Lãi trên TikTok Shop|Profit on TikTok Shop
Lãi dưới 12% giá bán được đánh dấu “mỏng”. Chưa gồm quảng cáo, mã giảm giá và hàng hoàn.|Profit under 12% of price is marked thin. Ads, vouchers and returns are not included.
Thông tin shop và người cùng làm|Shop details and teammates
Đăng xuất|Sign out
Nhóm cài đặt|Settings sections
Thành viên|Members
Thông báo|Notifications
Email liên hệ|Contact email
Ngành hàng chính|Main category
Mỹ phẩm|Cosmetics
Thời trang|Fashion
Lưu thay đổi|Save changes
Mời|Invite
Chủ shop|Owner
Nhắc giấy tờ sắp hết hạn qua email|Email me before documents expire
Báo khi đăng sản phẩm thất bại|Tell me when publishing fails
Báo cáo lãi lỗ hằng tuần|Weekly profit report
Đã lưu (mô phỏng)|Saved (simulated)
Mời thành viên|Invite a member
Đã gửi lời mời (mô phỏng)|Invitation sent (simulated)
Vai trò|Role
Chỉ xem|View only
Gửi lời mời|Send invite
Đăng bán|Listing
Đăng qua API|API publishing
Quản lý|Manage
mục cần xử lý|items to handle
Bỏ qua menu|Skip the menu
Menu chính|Main menu
Mở menu|Open menu
Bản mockup, dữ liệu minh họa|Mockup, sample data
Thông báo: 7 lỗi cần sửa|Notifications: 7 issues to fix
Tài khoản của Lan Anh|Lan Anh's account
Đã xóa dòng|Row removed
Đã lưu|Saved
Đã áp dụng cho tất cả phân loại|Applied to all variations
Nhập ít nhất một giá trị để áp dụng|Enter at least one value to apply
Cần chọn|Needs a field
Đã ghép|Matched
Vui lòng điền trường này.|Fill in this field.
Email chưa đúng định dạng, ví dụ ten@shop.vn.|Email format is wrong, for example name@shop.vn.
Giá trị chưa hợp lệ.|This value is not valid.
Sắp xếp theo|Sort by
Mặc định|Default
Trợ lý|Assistant
Trợ lý DSeller|DSeller assistant
Chọn câu hỏi. Trợ lý chỉ gợi ý, bạn là người quyết định.|Pick a question. The assistant only suggests; you decide.
Vì sao sản phẩm bị chặn?|Why are products blocked?
SKU nào đang lỗ?|Which SKUs lose money?
Giấy tờ nào sắp hết hạn?|Which documents expire soon?
Có 4 lỗi chặn đăng trên 2 sản phẩm. Sửa Serum trước vì lỗi đó chặn cả hai sàn.|4 blocking errors on 2 products. Fix the serum first: it is blocked on both marketplaces.
Sửa Serum Vitamin C|Fix Serum Vitamin C
SKU đang lỗ trên Shopee:|SKUs losing money on Shopee:
Xem giá đề xuất|See suggested price
Phiếu công bố Toner hoa cúc còn 12 ngày. Giấy ủy quyền thương hiệu còn 27 ngày.|The chamomile toner declaration has 12 days left, the brand authorisation 27.
Mở giấy tờ|Open documents
Có cảnh báo|With warnings
Nhập giá vốn để tính giá.|Enter a cost to get a price.
Tổng phí và lãi từ 100% trở lên. Hãy giảm lãi mong muốn.|Fees plus margin reach 100% or more. Lower the target margin.
Giá vốn + đóng gói|Cost + packaging
Phí theo %|Percentage fees
Phí mỗi đơn|Per-order fee
Tiền lãi|Profit
Giá bán gồm những gì|What the price is made of
Giá hòa vốn (không lãi, không lỗ)|Break-even price
Giá đang bán|Current price
Lãi ở giá đang bán|Profit at current price
Đã áp dụng giá cho sản phẩm (mô phỏng)|Prices applied to the product (simulated)
Đã điền thuộc tính gợi ý, hãy kiểm tra lại|Suggested attributes filled, please check them
Sẵn sàng đăng|Ready to list
`;
  const map = new Map(EN.trim().split("\n").map((l) => l.split("|")));
  const RULES = [
    [/^Giá vốn (\d+ml)$/, "Cost $1"],
    [/^Giá (Shopee|TikTok) (\d+ml)$/, "$1 price $2"],
    [/^Tồn (\d+ml)$/, "Stock $1"],
    [/^Xóa phân loại (\d+ml)$/, "Remove variation $1"],
    [/^(.*) · DSeller$/, (m, a) => `${tr(a)} · DSeller`],
    [/^Lỗi: (.*)$/, (m, a) => `Error: ${tr(a)}`],
    [/^DSeller: (.*)$/, (m, a) => `DSeller: ${tr(a)}`],
    [/^Còn (\d+) lỗi trước khi đăng$/, "$1 errors left before listing"],
    [/^(\d+) lỗi$/, (m, n) => `${n} error${n === "1" ? "" : "s"}`],
    [/^Còn (\d+) trường cần sửa$/, "$1 fields need fixing"],
    [/^Cần ít nhất (\d+) ký tự\.$/, "Use at least $1 characters."],
    [/^Giá trị nhỏ nhất là (.+)\.$/, "The smallest value is $1."],
    [/^Giá thấp hơn hòa vốn\. Giá tối thiểu: (.*)$/, "Price below break-even. Minimum: $1"],
    [/^Còn (\d+) ngày$/, "$1 days left"],
    [/^Kem chống nắng SPF50\+: (.*)$/, "Kem chống nắng SPF50+: $1"],
    [/^Toner hoa cúc 200ml: còn 12 ngày$/, "Toner hoa cúc 200ml: 12 days left"],
    [/^Son kem lì Mộc \(450×450\)$/, "Son kem lì Mộc (450×450)"],
    [/^Giá ([\d.]+₫) thấp hơn giá hòa vốn ([\d.]+₫)\.$/, "Price $1 is below break-even $2."],
    [/^([^:]+): ([^:]+)$/, (m, a, b) => (map.has(a) || map.has(b) ? `${tr(a)}: ${tr(b)}` : m)],
  ];
  const money = (s) => (s.includes("₫") ? s.replace(/(\d)\.(?=\d{3}(?!\d))/g, "$1,") : s);
  function tr(s) {
    const key = s.trim().replace(/\s+/g, " ");
    if (!key) return s;
    let out = map.get(key);
    if (out === undefined) for (const [re, to] of RULES) if (re.test(key)) { out = key.replace(re, to); break; }
    out = money(out ?? key);
    return out === key ? s : s.replace(s.trim(), () => out);
  }
  const ATTRS = ["aria-label", "placeholder", "data-toast", "data-done", "data-label", "data-tip"];
  const walk = (node) => {
    if (node.nodeType === 3) { const v = tr(node.nodeValue); if (v !== node.nodeValue) node.nodeValue = v; return; }
    if (node.nodeType !== 1 || /^(SCRIPT|STYLE|TEXTAREA)$/.test(node.tagName)) return;
    for (const a of ATTRS) { const old = node.getAttribute(a); if (old) { const v = tr(old); if (v !== old) node.setAttribute(a, v); } }
    node.childNodes.forEach(walk);
  };
  const start = () => {
    walk(document.documentElement);
    new MutationObserver((list) => list.forEach((m) => (m.type === "childList" ? m.addedNodes.forEach(walk) : walk(m.target))))
      .observe(document.documentElement, { subtree: true, childList: true, characterData: true, attributes: true, attributeFilter: ATTRS });
  };
  // Start after the page scripts have built their parts; the observer covers later changes.
  document.addEventListener("DOMContentLoaded", start);
})();
