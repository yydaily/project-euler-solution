class Solver {
    static long squares(long k) {
        return k*(k+1)*(2*k+1)/6;
    }

    static long solve(int n) {
        long ans = n >= 3 ? 6 : 0;
        for (int u = 0; u*(u+1) <= n; ++u) {
            int low = Math.max(2, u);
            for (int v = -u; v <= u; ++v) {
                int room = 2*n - u*(u+1) - v*(v+1);
                if (room < low*(low+1)) continue;
                int high = (int)((Math.sqrt(4*room+1)-1)/2);
                long part = squares(high) - squares(low-1)
                               + (long)(high-low+1)*(u*u+v*v);
                ans = (ans + 2*part) % 433494437;
            }
        }
        return ans;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000));
    }
}
