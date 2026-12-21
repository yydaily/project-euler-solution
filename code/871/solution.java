class Solver {
    static int drifting(int n) {
        int[] next = new int[n], degree = new int[n], queue = new int[n], used = new int[n];
        for (int x = 0; x < n; ++x) {
            next[x] = (int) (((long) x*x*x + x + 1) % n);
            ++degree[next[x]];
        }
        int tail = 0, count = 0;
        for (int x = 0; x < n; ++x)
            if (degree[x] == 0) queue[tail++] = x;
        for (int i = 0; i < tail; ++i) {
            int x = queue[i], y = next[x];
            if (used[x] == 0 && used[y] == 0) {
                used[x] = used[y] = 1;
                ++count;
            }
            if (--degree[y] == 0) queue[tail++] = y;
        }
        // Cut each blocked cycle at an occupied vertex before handling free cycles.
        for (int pass = 0; pass < 2; ++pass) {
            for (int x = 0; x < n; ++x) {
                if (degree[x] == 0 || (pass == 0 && used[x] == 0)) continue;
                int pending = 0;
                for (int y = x; degree[y] > 0; y = next[y]) {
                    degree[y] = 0;
                    if (used[y] != 0) pending = 0;
                    else if (++pending == 2) {
                        ++count;
                        pending = 0;
                    }
                }
            }
        }
        return count;
    }

    static int solve() {
        int sum = 0;
        for (int n = 100001; n <= 100100; ++n) sum += drifting(n);
        return sum;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
