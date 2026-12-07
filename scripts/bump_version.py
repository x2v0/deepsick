import sys

ver = sys.argv[1].lstrip('v')
path = 'app/wta.yaml'
with open(path, 'r') as f:
    lines = f.readlines()

new_lines = []
for line in lines:
    if line.startswith('  versionCode:'):
        parts = line.split(':')
        code = int(parts[1].strip()) + 1
        new_lines.append(f'  versionCode: {code}\n')
    elif line.startswith('  versionName:'):
        new_lines.append(f'  versionName: "{ver}"\n')
    else:
        new_lines.append(line)

with open(path, 'w') as f:
    f.writelines(new_lines)
print(f'bumped: versionCode -> {code}, versionName -> {ver}')
