class Solver {
    static final int mask[] = {119, 36, 93, 109, 46, 107, 123, 39, 127, 111};

    static int digitSum(int n) {
        int sum = 0;
        for (; n > 0; n /= 10) sum += n % 10;
        return sum;
    }

    static int saved(int a, int b) {
        int total = 0;
        while (b > 0) {
            int common = mask[a % 10] & mask[b % 10];
            for (; common > 0; common &= common - 1) total += 2;
            a /= 10;
            b /= 10;
        }
        return total;
    }

    static int solve() {
        final int first = 10000001, end = 20000000;
        boolean[] composite = new boolean[(end - first + 1) / 2];
        int root = (int) Math.sqrt(end);
        boolean[] small = new boolean[root + 1];
        for (int p = 3; p * p < end; p += 2) {
            if (small[p]) continue;
            for (int j = p * p; j <= root; j += 2 * p) small[j] = true;
            int start = (((first + p - 1) / p) | 1) * p;
            for (int j = start; j < end; j += 2 * p) composite[(j - first) / 2] = true;
        }
        // An eight-digit input has digit sum at most 72.
        int[] tail = new int[73];
        for (int i = 10; i <= 72; ++i) {
            int s = digitSum(i);
            tail[i] = saved(i, s) + tail[s];
        }
        int total = 0;
        for (int p = first; p < end; p += 2) {
            if (composite[(p - first) / 2]) continue;
            int s = digitSum(p);
            total += saved(p, s) + tail[s];
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
