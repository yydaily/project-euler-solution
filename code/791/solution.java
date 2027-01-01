class Solver {
    static long squares(long k) {
        return k*(k+1)*(2*k+1)/6;
    }

    static long solve(int n) {
        long ans = n >= 3 ? 6 : 0;
        for (int u = 0; u*(u+1) <= n; ++u) {
            int low = Math.max(2, u);
            int limit = 2*n - u*(u+1);
            int high = (int)((Math.sqrt(4*limit+1)-1)/2);
            long below = squares(low-1);
            for (int v = 0; v <= u; ++v) {
                int room = limit - v*(v+1);
                while (high*(high+1) > room) --high;
                if (high < low) break;
                long count = high-low+1;
                long part = squares(high) - below + count*(u*u+v*v);
                // The partner -v-1 has the same upper bound and a larger square.
                if (v < u) part += part + count*(2*v+1);
                ans += 2*part;
            }
            ans %= 433494437;
        }
        return ans;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000));
    }
}
