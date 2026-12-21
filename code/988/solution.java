class Solver {
    static long solve(int a, int b) {
        long[] counts = new long[a+1], sums = new long[a+1];
        counts[a] = 1;
        for (int i = 1; i < b; ++i) {
            long count = 0, total = 0;
            for (int j = a; j > 0; --j) {
                int x = a*b-i*a-j*b;
                long oldCount = counts[j], oldSum = sums[j];
                if (x > 0) {
                    counts[j] += count;
                    sums[j] += total+count*x;
                }
                count += oldCount;
                total += oldSum;
            }
        }
        long answer = 0;
        for (long value : sums) answer += value;
        return answer;
    }

    public static void main(String[] args) {
        System.out.println(solve(19, 53));
    }
}
