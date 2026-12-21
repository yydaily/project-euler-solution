class Solver {
    static final long CAP = 10000000000000000L;
    static long[][][] memo = new long[34][32][105];

    static long countWays(int left, int mask, int rem) {
        if (left == 0) return mask == 31 && rem == 0 ? 1 : 0;
        long known = memo[left][mask][rem];
        if (known > 0) return known-1;
        long sum = 0;
        for (int i = 0; i < 5; ++i) {
            sum += countWays(left-1, mask ^ (1<<i), (rem*10+2*i+1)%105);
            if (sum >= CAP) {
                sum = CAP;
                break;
            }
        }
        memo[left][mask][rem] = sum+1;
        return sum;
    }

    static String solve(long rank) {
        int length = 5;
        while (rank > countWays(length,0,0)) {
            rank -= countWays(length,0,0);
            length += 2;
        }
        String answer = "";
        int mask = 0, rem = 0;
        for (int left = length-1; left >= 0; --left) {
            for (int i = 0; i < 5; ++i) {
                int next = (rem*10+2*i+1)%105;
                long size = countWays(left, mask ^ (1<<i), next);
                if (rank > size) rank -= size;
                else {
                    answer += (1+2*i);
                    mask ^= 1<<i;
                    rem = next;
                    break;
                }
            }
        }
        return answer;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000000000000L));
    }
}
