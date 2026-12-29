class Solver {
    static final int N = 50_000_000 - 1;
    static final int ROOT = (int) Math.sqrt(N);
    static final int LAST = ROOT + N / (ROOT + 1);

    static int index(int x) {
        return x <= ROOT ? x : LAST + 1 - N / x;
    }

    public static void main(String[] args) {
        int[] bounds = new int[LAST + 1];
        int[] one = new int[LAST + 1], three = new int[LAST + 1];
        for (int i = 1; i <= LAST; i++) {
            int x = i <= ROOT ? i : N / (LAST + 1 - i);
            bounds[i] = x;
            one[i] = (x - 1) / 4;
            three[i] = (x + 1) / 4;
        }

        for (int p = 3; p <= ROOT; p += 2) {
            int base1 = one[p - 1], base3 = three[p - 1];
            if (one[p] == base1 && three[p] == base3)
                continue;
            // Multiplication by 3 mod 4 swaps the two residue classes.
            int[] target1 = p % 4 == 1 ? one : three;
            int[] target3 = p % 4 == 1 ? three : one;
            for (int i = LAST; bounds[i] >= p * p; i--) {
                int q = index(bounds[i] / p);
                target1[i] -= one[q] - base1;
                target3[i] -= three[q] - base3;
            }
        }

        int count = three[index(N)];
        for (int factor : new int[]{4, 16}) {
            int i = index(N / factor);
            count += 1 + one[i] + three[i];
        }
        System.out.println(count);
    }
}
