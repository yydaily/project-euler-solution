class Solver {
    static long solve(int n) {
        final long mod = 1234567891;
        int width = n/3;
        int[] history = new int[width*(width+1)/2];
        long[] full = new long[n/2+1], part = new long[n/2+1];
        full[0] = 1;
        long[] lower = new long[n+1], prev = new long[n+1];
        java.util.Arrays.fill(prev, 1);
        long answer = 0;
        for (int a = 1; a < n; ++a) {
            for (int j = 1; j <= Math.min(a, n-a); ++j) {
                // Column j reads the entry from j rows ago before replacing it.
                int slot = j*(j-1)/2 + a%j;
                long older = a < 2*j ? full[a-j] : history[slot];
                part[j] = (part[j-1]+older) % mod;
                if (a+2*j <= n) history[slot] = (int)part[j];
            }
            if (2*a <= n) full[a] = part[a];

            // lower: excess <= a-2. prev: excess exactly a-1.
            long even = 0, odd = 0, smaller = 0;
            for (int b = 0; b < n-a; ++b) {
                smaller = (smaller + lower[b]) % mod;
                if (b%2 == 0) even = (even+prev[b]) % mod;
                else odd = (odd+prev[b]) % mod;
                int t = n-b;
                long ways = (smaller + (t%2 == 0 ? even : odd)) % mod;
                answer = (answer + part[Math.min(a, t-a)]*ways) % mod;

                lower[b] = (lower[b]+prev[b]) % mod;
                prev[b] = b > a ? part[Math.min(a, b-a)] : 0;
            }
        }
        return answer;
    }

    public static void main(String[] args) {
        System.out.println(solve(5000));
    }
}
