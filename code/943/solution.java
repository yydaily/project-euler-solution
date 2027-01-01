class Solver {
    static long[] lengths, sums, states;
    static long state, leftCount, total;

    static void emit(int a, int b, int depth, int symbol) {
        if (depth == 0) {
            --leftCount;
            total += symbol == 0 ? a : b;
            return;
        }
        long flag = 1L << (depth-1);
        long mask = 2*flag-1;
        long key = 4*flag + 2*(state & mask) + symbol;
        int index = key < lengths.length ? (int)key : -1;
        if (index >= 0 && lengths[index] > 0 && lengths[index] <= leftCount) {
            leftCount -= lengths[index];
            total += sums[index];
            state = (state & ~mask) | states[index];
            return;
        }

        long before = leftCount, old = total;
        int child = (state & flag) == 0 ? 0 : 1;
        int count = symbol == 0 ? a : b;
        long start = state;
        for (int done = 1; done <= count; ++done) {
            emit(a, b, depth-1, child);
            if (leftCount == 0) return;
            if (state == start && done < count) {
                long length = before-leftCount;
                long copies = Math.min(count/done, before/length);
                done *= (int)copies;
                leftCount = before-length*copies;
                total = old+(total-old)*copies;
                if (leftCount == 0) return;
            }
        }
        state ^= flag;
        if (index >= 0) {
            lengths[index] = before-leftCount;
            sums[index] = total-old;
            states[index] = state & mask;
        }
    }

    static long prefix(int a, int b, long n) {
        int depth = 0, cap = 0;
        while ((1L << depth) < n) ++depth;
        for (long x = n; x >= a+b; x /= a+b) ++cap;
        lengths = new long[4 << cap];
        sums = new long[4 << cap];
        states = new long[4 << cap];
        state = total = 0;
        leftCount = n;
        emit(a, b, depth, 0);
        return total;
    }

    static long solve(int limit, long n) {
        long answer = 0;
        for (int a = 2; a <= limit; ++a)
            for (int b = 2; b <= limit; ++b)
                if (a != b) answer = (answer + prefix(a, b, n)) % 2233222333L;
        return answer;
    }

    public static void main(String[] args) {
        System.out.println(solve(223, 22332223332233L));
    }
}
