class Solver {
    static long solve(int n) {
        int[] value = new int[n+1];
        long[][] ways = new long[n+1][2*n+1];
        ways[0][n] = 1;
        for (int k = 1; k <= n; ++k) {
            int child = 2*value[(k-1)/2];
            value[k] = k%2 == 1 ? Math.max(0, child+1) : Math.min(0, child-1);
            for (int s = k; s <= n; ++s)
                for (int v = k-s; v <= s-k; ++v)
                    ways[s][n+v+value[k]] += ways[s-k][n+v];
        }
        long answer = 0;
        for (int i = 0; i <= n; ++i) answer += ways[n][i];
        return answer;
    }

    public static void main(String[] args) {
        System.out.println(solve(300));
    }
}
