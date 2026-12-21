class Solver {
    static long solve(int n) {
        int limit = n/2;
        int[] phi = new int[limit+1], root = new int[limit+1];
        java.util.Arrays.fill(root, 1);
        for (int i = 1; i <= limit; ++i) phi[i] = i;
        for (int p = 2; p <= limit; ++p) {
            if (phi[p] != p) continue;
            for (int i = p; i <= limit; i += p) phi[i] -= phi[i]/p;
        }
        // root[i] is the largest k with k*k dividing 2*i.
        for (int k = 2; k*k <= n; ++k) {
            int step = k*k/(k%2 == 0 ? 2 : 1);
            for (int i = step; i <= limit; i += step) root[i] = k;
        }
        long odd = (n+1)/2, total = -odd*odd;
        for (int i = 1; i <= limit; ++i) {
            long count = limit/i;
            long weight = phi[i]*(i%2 == 0 ? 2 : 1);
            total += weight*root[i]*(count*(count+1)/2);
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(12345678));
    }
}
