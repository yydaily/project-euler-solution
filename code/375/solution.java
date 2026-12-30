import java.util.Arrays;

class Solver {
    static long solve(long n) {
        long mod = 50515093, first = 290797L * 290797 % mod;
        long x = first, minimum = x, period = 1, pos = 1;
        while (period < n && (x = x*x % mod) != first) {
            ++period;
            if (x < minimum) {
                minimum = x;
                pos = period;
            }
        }

        // Subtract the global minimum. At a zero the suffix stack resets.
        long answer = minimum * (n*(n+1)/2), suffix = 0;
        long cycles = (n-pos) / period, tail = (n-pos) % period;
        long sum = 0;
        x = first;
        long[] values = new long[32], counts = new long[32];
        int size = 0;
        for (long i = 1; i <= Math.min(n, pos + period); ++i) {
            long value = x - minimum, count = 1;
            while (size > 0 && values[size - 1] >= value) {
                --size;
                suffix -= values[size] * counts[size];
                count += counts[size];
            }
            if (value > 0) {
                if (size == values.length) {
                    values = Arrays.copyOf(values, size * 2);
                    counts = Arrays.copyOf(counts, size * 2);
                }
                values[size] = value;
                counts[size++] = count;
                suffix += value * count;
            }
            sum += suffix;
            if (i == pos) {
                answer += sum;
                sum = 0;
            }
            if (i == pos + tail) answer += sum;
            x = x*x % mod;
        }
        return answer + cycles * sum;
    }

    public static void main(String[] args) {
        System.out.println(solve(2000000000L));
    }
}
