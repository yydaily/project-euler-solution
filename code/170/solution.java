class Solver {
    static int extend(int mask, int value) {
        do {
            int bit = 1 << (value % 10);
            if ((mask & bit) != 0) return -1;
            mask |= bit;
            value /= 10;
        } while (value != 0);
        return mask;
    }

    static boolean finish(char[] text, int start, int factor, int mask) {
        if (start == 10) return mask == 1023;
        int product = 0;
        for (int i = start; i < 10; ++i) {
            if (i > start && text[start] == '0') break;
            product = product * 10 + (text[i] - '0');
            if (product % factor != 0) continue;
            int updated = extend(mask, product / factor);
            if (updated >= 0 && finish(text, i + 1, factor, updated)) return true;
        }
        return false;
    }

    static boolean valid(char[] text) {
        int first = 0;
        for (int cut = 1; cut < 10; ++cut) {
            // The first two inputs use at most nine digits and cannot both start with 9.
            if (cut == 9 && text[0] == '9') break;
            first = first * 10 + (text[cut - 1] - '0');
            if (first % 3 != 0) continue;
            // The common factor divides every product, hence their concatenation.
            int rest = 0;
            for (int i = cut; i < 10; ++i) rest = rest * 10 + (text[i] - '0');
            int common = first;
            while (rest != 0) {
                int r = common % rest;
                common = rest;
                rest = r;
            }
            for (int d = 1; d * d <= common; ++d) {
                if (common % d != 0) continue;
                for (int factor : new int[]{d, common / d}) {
                    if (factor % 3 != 0) continue;
                    int mask = extend(extend(0, factor), first / factor);
                    if (mask >= 0 && finish(text, cut, factor, mask)) return true;
                }
            }
        }
        return false;
    }

    static boolean search(char[] text, int pos, int used) {
        if (pos == 10) return valid(text);
        for (int digit = 9; digit >= 0; --digit) {
            if ((used & (1 << digit)) != 0 || (pos == 0 && digit == 0)) continue;
            text[pos] = (char) ('0' + digit);
            if (search(text, pos + 1, used | (1 << digit))) return true;
        }
        return false;
    }

    public static void main(String[] args) {
        char[] text = new char[10];
        if (search(text, 0, 0)) System.out.println(text);
    }
}
