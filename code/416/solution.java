class Solver {
    static final long mod = 1000000000L;

    static long[][] multiply(long[][] a, long[][] b, int size) {
        long[][] result = new long[a.length][size];
        for (int i = 0; i < a.length; i++) {
            long[] row = result[i];
            // Eight products plus one residue fit in a signed 64-bit integer.
            for (int start = 0; start < size; start += 8) {
                for (int k = start; k < size && k < start + 8; ++k) {
                    long factor = a[i][k];
                    if (factor == 0) continue;
                    for (int j = 0; j < size; ++j) row[j] += factor * b[k][j];
                }
                for (int j = 0; j < size; ++j) row[j] %= mod;
            }
        }
        return result;
    }

    public static void main(String[] args) {
        int frogs = 20;
        long[][] choose = new long[frogs + 1][frogs + 1];
        for (int n = 0; n < frogs + 1; n++) {
            choose[n][0] = 1;
            choose[n][n] = 1;
            for (int k = 1; k < n; k++) {
                choose[n][k] = choose[n - 1][k - 1] + choose[n - 1][k];
            }
        }
        int[][] id = new int[frogs + 1][frogs + 1];
        int states = 0;
        for (int a = 0; a < frogs + 1; a++) {
            for (int b = 0; b < frogs - a + 1; b++) {
                id[a][b] = states;
                states += 1;
            }
        }
        // full counts fully covered transitions, skip counts exactly one missed square.
        int size = states;
        long[][] full = new long[size][size], skip = new long[size][size];
        for (int a = 0; a < frogs + 1; a++) {
            for (int b = 0; b < frogs - a + 1; b++) {
                int c = frogs - a - b;
                int src = id[a][b];
                for (int one = 0; one < a + 1; one++) {
                    for (int two = 0; two < a - one + 1; two++) {
                        int dest = id[b + one][c + two];
                        long ways = choose[a][one] * choose[a - one][two];
                        if (b + one == 0) {
                            skip[src][dest] = ways;
                        } else {
                            full[src][dest] = ways;
                        }
                    }
                }
            }
        }
        int start = id[frogs][0];
        long[][] row = new long[1][size], missed = new long[1][size];
        row[0][start] = 1;
        for (long steps = 1000000000000L - 1; steps > 0; steps >>= 1) {
            if ((steps & 1) != 0) {
                long[][] extra = multiply(row, skip, size);
                missed = multiply(missed, full, size);
                for (int j = 0; j < size; ++j)
                    missed[0][j] = (missed[0][j] + extra[0][j]) % mod;
                row = multiply(row, full, size);
            }
            if (steps == 1) break;
            long[][] extra = multiply(full, skip, size);
            skip = multiply(skip, full, size);
            for (int i = 0; i < size; ++i)
                for (int j = 0; j < size; ++j)
                    skip[i][j] = (skip[i][j] + extra[i][j]) % mod;
            full = multiply(full, full, size);
        }
        System.out.println((row[0][start] + missed[0][start]) % mod);
    }
}
