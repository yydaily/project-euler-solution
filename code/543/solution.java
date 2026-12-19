class Solver {
    static int pi(int n) {
        if (n < 2) return 0;
        int root = (int)Math.sqrt(n);
        int[] small = new int[root+1], large = new int[root+1];
        for (int i = 1; i <= root; ++i) {
            small[i] = i-1;
            large[i] = n/i-1;
        }
        for (int p = 2; p <= root; ++p) {
            int before = small[p-1];
            if (small[p] == before) continue;
            for (int i = 1; i <= root && i <= n/(p*p); ++i) {
                int d = i*p;
                large[i] -= (d <= root ? large[d] : small[n/d])-before;
            }
            for (int j = root; j >= p*p; --j) small[j] -= small[j/p]-before;
        }
        return large[1];
    }

    static long count(int n) {
        int pairs = Math.max(0, n/2-1)+Math.max(0, pi(n-2)-1);
        long length = Math.max(0, n/2-2);
        return pi(n)+pairs+length*(n-4-length);
    }

    static long solve() {
        int a = 1, b = 1;
        long total = 0;
        for (int i = 3; i <= 44; ++i) {
            int next = a+b;
            a = b;
            b = next;
            total += count(b);
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
