class Solver {
    static long solve(int n) {
        int[] value = new int[n+1];
        long[][] ways = new long[n+1][n/2+1];
        ways[0][0] = 1;
        for (int k = 1; k <= n; ++k) {
            int child = 2*value[(k-1)/2];
            value[k] = k%2 == 1 ? Math.max(0, child+1) : Math.min(0, child-1);
            // Store score + floor(s/2), which never decreases when adding a pile.
            for (int s = k; s <= n; ++s) {
                int shift = s/2 - (s-k)/2 + value[k];
                int high = Math.min(3*(s-k)/2, (n-s%2)/2-shift);
                for (int i = 0; i <= high; ++i)
                    ways[s][i+shift] += ways[s-k][i];
            }
        }
        long answer = 0;
        for (int i = 0; i <= n/2; ++i) answer += ways[n][i];
        return answer;
    }

    public static void main(String[] args) {
        System.out.println(solve(300));
    }
}
