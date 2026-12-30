class Solver {
    static long search(int d, int slots, long[] power,
                       long total, int digits, long code, long limit) {
        return search(d, slots, power, total, digits, code, limit, 0);
    }

    static long search(int d, int slots, long[] power, long total, int digits,
                       long code, long limit, long units) {
        // The selected digits are all at least d+1.
        if (total + slots*power[d] + 1 < (d+1)*units) return 0;
        long answer = 0;
        if (d == 1) {
            long delta = (total - digits) % 9;
            if (delta != 1 && delta != 8) return 0;
            long candidate = total + (delta == 8 ? 1 : -1);
            for (int ones = 0; ones <= slots; ++ones) {
                long n = candidate + ones;
                if (n >= limit) break;
                long mask = 0;
                for (long v = n; v > 0; v /= 10) {
                    int digit = (int) (v % 10);
                    if (digit > 0) mask += 1L << (5 * digit);
                }
                if (mask == code + 32 * ones) answer += n;
            }
            return answer;
        }
        for (int used = 0; used <= slots && total <= limit; ++used) {
            answer += search(d - 1, slots - used, power, total, digits, code, limit, units);
            units = 10*units+1;
            total += power[d];
            digits += d;
            code += 1L << (5 * d);
        }
        return answer;
    }

    static long solve(int width) {
        long limit = 1, answer = 0;
        for (int i = 0; i < width; ++i) limit *= 10;
        long[] power = new long[10];
        java.util.Arrays.fill(power, 1);
        while (true) {
            for (int d = 2; d <= 9; ++d)
                power[d] = Math.min(limit + 1, power[d] * d * d);
            if (power[2] > limit) return answer;
            answer += search(9, width, power, 0, 0, 0, limit);
        }
    }

    public static void main(String[] args) {
        System.out.println(solve(16));
    }
}
