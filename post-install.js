const fs = require('fs');
const path = require('path');

const mkdir = function(dir) {
  fs.mkdirSync(dir, { recursive: true, mode: 0o755 });
};

const copyDir = function(src, dest) {
  mkdir(dest);
  const files = fs.readdirSync(src);
  for(let i = 0; i < files.length; i++) {
    const srcPath = path.join(src, files[i]);
    const destPath = path.join(dest, files[i]);
    const current = fs.lstatSync(srcPath);
    if(current.isDirectory()) {
      copyDir(srcPath, destPath);
    } else if(current.isSymbolicLink()) {
      const symlink = fs.readlinkSync(srcPath);
      if (fs.existsSync(destPath)) {
        fs.unlinkSync(destPath);
      }
      fs.symlinkSync(symlink, destPath);
    } else {
      fs.copyFileSync(srcPath, destPath);
    }
  }
};

copyDir('./node_modules/@fortawesome/fontawesome-free/scss', './assets/styles/fontawesome');
copyDir('./node_modules/@fortawesome/fontawesome-free/webfonts', './static/fonts');
copyDir('./node_modules/bootstrap/scss', './assets/styles/bootstrap');
