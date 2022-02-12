lua << EOF
require('go').setup({
  test_flags = { '-v', '-count=1' },
  test_popup_width = 120,
  test_open_cmd = 'tabedit',
  tags_options = {'-sort'},
  tags_transform = 'camelcase',
})
EOF
" vim:tw=78:sw=4:ts=8:ft=lua
