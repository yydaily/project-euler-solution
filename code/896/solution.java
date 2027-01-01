import java.util.ArrayList;

class Solver {
    static int gcd(int a, int b) {
        return b == 0 ? a : gcd(b, a % b);
    }

    static boolean match( long masks[], int i, int size, long used) {
        if (i == size) return true;
        long free = masks[i] & ~used;
        while (free != 0) {
            long bit = free & -free;
            if (match(masks, i+1, size, used | bit)) return true;
            free -= bit;
        }
        return false;
    }

    static long solve() {
        long[][] options = new long[37][36], group = new long[36][37];
        for (int d = 1; d <= 36; ++d)
            for (int r = 0; r < 36; ++r)
                for (int j = 0; j < 36; ++j) {
                    if (r < d && (r+j) % d == 0) options[d][r] |= 1L << j;
                    if (gcd(r+j,36) == gcd(d,36)) group[r][d] |= 1L << j;
                }

        ArrayList<Long> starts = new ArrayList<>();
        for (long a = 1; a <= 36; ++a) starts.add(a);
        int factors[] = {8,3,5,7,11,13,17,5,19,23,29,31};
        long modulus = 36;
        for (int factor : factors) {
            int[] divisors = new int[36];
            int size = 0;
            for (int d = 36; d > 0; --d)
                if (modulus*factor % d == 0 && 36 % d != 0) divisors[size++] = d;
            ArrayList<Long> accepted = new ArrayList<>();
            long[] masks = new long[36];
            // Increasing shifts preserve the order of the representatives.
            for (int shift = 0; shift < factor; ++shift) {
                for (long base : starts) {
                    long a = base + shift*modulus;
                    int r = (int)(base % 36);
                    int i = 0;
                    for (; i < size; ++i) {
                        int d = divisors[i];
                        masks[i] = options[d][(int)(a % d)] & group[r][d];
                        if (masks[i] == 0) break;
                    }
                    if (i == size && match(masks, 0, size, 0)) {
                        accepted.add(a);
                        if (size == 27 && accepted.size() == 36) return a;
                    }
                }
            }
            starts = accepted;
            modulus *= factor;
        }
        return starts.get(35);
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
