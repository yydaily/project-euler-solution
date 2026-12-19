class Solver {
    static class Jump {
        long end, count;
        Jump(long value, long steps) {
            end = value;
            count = steps;
        }
    }

    static java.util.Map<Long, Jump> memo = new java.util.HashMap<>();

    static Jump jump(long scale, int level, int prefix, long offset) {
        if (scale == 1) return new Jump(prefix, 1);
        // The offset at entry and the prefix digit sum are both below 256.
        long key = ((level*256+prefix)*256)+offset;
        Jump known = memo.get(key);
        if (known != null) return known;
        long unit = scale/10, count = 0;
        while (offset < scale) {
            int digit = (int)(offset/unit);
            Jump part = jump(unit, level-1, prefix+digit, offset%unit);
            offset = digit*unit+part.end;
            count += part.count;
        }
        Jump result = new Jump(offset, count);
        memo.put(key, result);
        return result;
    }

    static long solve(long n) {
        long value = 1, left = n-1, scale = 100000000000000000L;
        int level = 17;
        while (left > 0) {
            long high = value/scale;
            int sum = 0;
            for (long x = high; x > 0; x /= 10) sum += (int)(x%10);
            Jump step = jump(scale, level, sum, value%scale);
            if (step.count <= left) {
                value = high*scale+step.end;
                left -= step.count;
            } else {
                scale /= 10;
                --level;
            }
        }
        return value;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000000L));
    }
}
