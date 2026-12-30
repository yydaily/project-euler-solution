class Solver {
    static final int N = 1000;
    static final int WORDS = N / 64 + 2;  // One zero word for windows crossing the end.
    static final long[][] pairs = new long[N + 1][WORDS];
    static final long[][] fixed = new long[N + 1][WORDS];
    static final long[][] byGap = new long[N + 1][WORDS];
    static final long[][] triples = new long[N + 1][WORDS];

    static void set(long[] row, int i) {
        row[i / 64] |= 1L << (i % 64);
    }

    static long window(long[] row, int start) {
        int i = start / 64, shift = start % 64;
        if (shift == 0) return row[i];
        return (row[i] >>> shift) | (row[i + 1] << (64 - shift));
    }

    static void mark(int a, int b, int c) {
        set(pairs[a], b);
        set(fixed[c], b - a);
        set(byGap[b - a], c);
    }

    public static void main(String[] args) {
        long total = 0;
        for (int x = 0; x <= N; ++x) {
            for (int y = x; y <= N; ++y) {
                if ((window(pairs[x], y) & 1) != 0) continue;
                int gap = y - x;
                for (int start = y; start <= N; start += 64) {
                    // Bit i represents the candidate z = start + i.
                    long blocked = window(pairs[x], start) | window(pairs[y], start)
                                 | window(fixed[x], start - y) | window(fixed[y], start - x)
                                 | window(byGap[gap], start) | window(triples[gap], start - x);
                    if (~blocked == 0) continue;
                    int z = start + Long.numberOfTrailingZeros(~blocked);
                    if (z > N) break;
                    total += x + y + z;
                    mark(x, y, z);
                    mark(x, z, y);
                    mark(y, z, x);
                    set(triples[gap], z - x);
                    break;  // Larger z can move to this losing position.
                }
            }
        }
        System.out.println(total);
    }
}
