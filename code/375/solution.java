import java.util.ArrayDeque;

class Solver {
    static long solve(long n) {
        long mod = 50515093, first = 290797L * 290797 % mod;
        long x = first, minimum = x, period = 1, pos = 1;
        while ((x = x*x % mod) != first) {
            ++period;
            if (x < minimum) {
                minimum = x;
                pos = period;
            }
        }

        // Subtract the global minimum. At a zero the suffix stack resets.
        long answer = minimum * (n*(n+1)/2), suffix = 0;
        ArrayDeque<long[]> stack = new ArrayDeque<>();
        for (long i = 1; i <= Math.min(n, pos + period); ++i) {
            long value = x - minimum, count = 1;
            while (!stack.isEmpty() && stack.peek()[0] >= value) {
                long[] old = stack.pop();
                suffix -= old[0] * old[1];
                count += old[1];
            }
            if (value > 0) {
                stack.push(new long[]{value, count});
                suffix += value * count;
            }
            long copies = i <= pos ? 1 : 1 + (n-i)/period;
            answer += copies * suffix;
            x = x*x % mod;
        }
        return answer;
    }

    public static void main(String[] args) {
        System.out.println(solve(2000000000L));
    }
}
