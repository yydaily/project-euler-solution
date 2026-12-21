class Solver {
    static final long A = 25214903917L, MASK = (1L << 48)-1;

    static boolean matches(long x, int[] digits, int radix) {
        for (int i = 1; i < 9; ++i) {
            x = (A*x+11) & MASK;
            if ((int)((x >> 16)%radix) != digits[i]%radix) return false;
        }
        return true;
    }

    static long state(String word) {
        int[] digits = new int[9];
        for (int j = 0; j < 9; ++j) {
            char c = word.charAt(j);
            digits[j] = c >= 'a' ? c-'a' : c-'A'+26;
        }
        long result = 0;
        int found = 0;
        for (long low = 0; low < 65536; ++low) {
            long first = ((long)digits[0] << 16) + low;
            if (!matches(first, digits, 4)) continue;
            for (long s = first; s <= MASK; s += 52*65536) {
                if (matches(s, digits, 52)) {
                    result = s;
                    ++found;
                }
            }
        }
        if (found != 1) throw new IllegalStateException("Expected one match");
        return result;
    }

    static long solve() {
        long x = state("PuzzleOne"), target = state("LuckyText");
        long steps = 0, a = A, b = 11;
        for (long bit = 1; bit <= MASK; bit <<= 1) {
            if (((x^target) & bit) != 0) {
                x = (a*x+b) & MASK;
                steps += bit;
            }
            b = ((a+1)*b) & MASK;
            a = (a*a) & MASK;
        }
        return steps;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
