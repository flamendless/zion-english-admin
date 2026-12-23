#!/usr/bin/env node
import { drawCover } from 'knigopis-pereplet';

const title = process.argv[2] ?? '';
const author = process.argv[3] ?? '';

if (!title.trim()) {
	process.stderr.write('title required\n');
	process.exit(1);
}

const cover = drawCover({ title: title.trim(), author: author.trim() });
process.stdout.write(cover.svg);