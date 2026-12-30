class Solver {
    static long solve(int n) {
        if (n == 0) return 0;
        int cap = 2*n+1;
        int[] len = new int[cap], link = new int[cap], zero = new int[cap], one = new int[cap];
        int last = 1, size = n+1;
        long rem = 0;
        for (int i = 0; i < n; ++i) {
            rem += 9227465;
            int bit = Integer.bitCount(i) & 1;
            if (rem >= 14930352) {
                rem -= 14930352;
                bit ^= 1;
            }
            int[] next = bit == 0 ? zero : one;
            int p = last, cur = i+2;
            len[cur] = len[last]+1;
            while (p != 0 && next[p] == 0) {
                next[p] = cur;
                p = link[p];
            }
            if (p == 0) link[cur] = 1;
            else {
                int q = next[p];
                if (len[p]+1 == len[q]) link[cur] = q;
                else {
                    int clone = ++size;
                    len[clone] = len[p]+1;
                    link[clone] = link[q];
                    zero[clone] = zero[q];
                    one[clone] = one[q];
                    while (p != 0 && next[p] == q) {
                        next[p] = clone;
                        p = link[p];
                    }
                    link[cur] = link[q] = clone;
                }
            }
            last = cur;
        }
        // Prefix states are 2..n+1. All subsequent states are clones.
        int[] degree = zero, occ = one;
        java.util.Arrays.fill(degree, 0);
        occ[1] = 0;
        for (int i = 2; i <= size; ++i) {
            ++degree[link[i]];
            occ[i] = i <= n+1 ? 1 : 0;
        }
        for (int i = 2; i <= size; ++i) {
            int v = i;
            while (v != 1 && degree[v] == 0) {
                degree[v] = -1;
                int p = link[v];
                occ[p] += occ[v];
                --degree[p];
                v = p;
            }
        }
        int[] best = degree;
        java.util.Arrays.fill(best, 0, n+1, 0);
        for (int v = 2; v <= size; ++v)
            best[occ[v]] = Math.max(best[occ[v]], len[v]);
        long ans = 0;
        int longest = 0;
        for (int i = n; i > 0; --i) {
            longest = Math.max(longest, best[i]);
            ans += longest;
        }
        return ans;
    }

    public static void main(String[] args) {
        System.out.println(solve(5000000));
    }
}
