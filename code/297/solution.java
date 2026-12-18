class Solver {
    static long total(long limit) {
        // sums[i] counts terms in all representations below fib[i].
        long[] fib = new long[92], sums = new long[92];
        fib[0] = 1;
        fib[1] = 2;
        sums[1] = 1;
        int i = 1;
        while (fib[i] < limit) {
            sums[i + 1] = sums[i] + sums[i - 1] + fib[i - 1];
            fib[i + 1] = fib[i] + fib[i - 1];
            ++i;
        }
        long result = 0;
        for (; i >= 0; --i) {
            if (fib[i] <= limit) {
                limit -= fib[i];
                result += sums[i] + limit;
            }
        }
        return result;
    }

    public static void main(String[] args) {
        System.out.println(total(100000000000000000L));
    }
}
