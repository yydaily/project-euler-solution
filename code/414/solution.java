class Solver {
    static final long MOD = 1000000000000000000L;

    static int index(int x, int y) {
        return x * (x + 1) / 2 + y;
    }

    static int successor(int x, int y, int b) {
        if (y == 0) {
            int a = Math.max(x - 1, b - x);
            return index(a, b - 1 - a);
        }
        int u = Math.min(x, b - x), v = Math.min(y - 1, b - 1 - y);
        return index(b - 1 - Math.min(u, v), Math.max(b - u, b - 2 - v) - Math.max(u, v));
    }

    static long total(int b) {
        int size = index(b, 0);
        int[] next = new int[size];
        int[] steps = new int[size];
        for (int x = 1; x < b; ++x) {
            for (int y = 0; y <= x; ++y) {
                int i = index(x, y);
                next[i] = successor(x, y, b);
                if (next[i] == i) steps[i] = 1;
            }
        }
        long sum = -1;  // The constant itself needs zero steps.
        for (int x = 1; x < b; ++x) {
            for (int y = 0; y <= x; ++y) {
                int i = index(x, y), j = i, len = 0;
                while (steps[j] == 0) {
                    j = next[j];
                    ++len;
                }
                len += steps[j];
                for (j = i; steps[j] == 0; j = next[j]) steps[j] = len--;
                long weight = 120 * y * (x - y) - 20;
                if (x == y) weight = 30 * x - 10;
                if (y == 0) weight = 20 * x - 10;
                sum = (sum + weight * (b - x) * steps[i]) % MOD;
            }
        }
        return sum;
    }

    public static void main(String[] args) {
        long answer = 0;
        for (int k = 2; k <= 300; ++k) answer = (answer + total(6 * k + 3)) % MOD;
        System.out.println(answer);
    }
}
