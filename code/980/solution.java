class Solver {
    static long solve(int n) {
        int[][] next = new int[8][3];
        for (int s = 0; s < 8; ++s) {
            int a = s & 3;
            for (int b = 1; b <= 3; ++b) {
                boolean flip = a != 0 && (a == b || b == a%3+1);
                next[s][b-1] = s ^ b ^ (flip ? 4 : 0);
            }
        }

        long seed = 88888888;
        long[] freq = new long[8];
        for (int i = 0; i < n; ++i) {
            int state = 0;
            for (int j = 0; j < 50; ++j) {
                state = next[state][(int)(seed%3)];
                seed = 8888*seed % 888888883;
            }
            ++freq[state];
        }
        long answer = 0;
        for (int s = 0; s < 8; ++s) {
            int inverse = (s & 3) == 0 ? s : s ^ 4;
            answer += freq[s]*freq[inverse];
        }
        return answer;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000));
    }
}
