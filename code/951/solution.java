class Solver {
    static long solve(int n) {
        long[] ways = new long[n+1], prev = new long[n+1];
        prev[0] = 1;
        java.util.Arrays.fill(ways, 1);
        long unfair = 0;
        for (int k = 1; k <= n; ++k) {
            long[] row = new long[n+1];
            long prefix = 0;
            for (int s = 1; s <= n; ++s) {
                ways[s] += ways[s-1];
                prefix += prev[s-1];
                row[s] = prefix - (s >= 2 ? prev[s-2] : 0);
            }
            // k runs of each color or k runs versus k-1.
            unfair += 2*row[n]*(row[n]+prev[n]);
            prev = row;
        }
        return ways[n] - unfair;
    }

    public static void main(String[] args) {
        System.out.println(solve(26));
    }
}
