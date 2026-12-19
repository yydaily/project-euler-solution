import java.util.HashMap;
import java.util.Map;

class Solver {
    record State(int level, boolean second, long target) {}
    static final Map<State, Long> memo = new HashMap<>();

    static long count(int level, boolean second, long target) {
        // A(m+1) = A(m) B(m), B(m+1) = A(m) -B(m).
        if (level == 0) return target == 1 ? 1 : 0;
        long shift = 1L << (level/2);
        if (Math.abs(target) > 4*shift) return 0;
        State key = new State(level, second, target);
        if (memo.containsKey(key)) return memo.get(key);
        long right = second ? shift-target : target-shift;
        long value = count(level-1, false, target) + count(level-1, true, right);
        memo.put(key, value);
        return value;
    }

    static long locate(long target, long rank) {
        int level = 0;
        while (count(level, false, target) < rank) ++level;
        long index = 0;
        boolean second = false;
        for (; level > 0; --level) {
            long left = count(level-1, false, target);
            if (rank <= left) {
                second = false;
            } else {
                rank -= left;
                index += 1L << (level-1);
                long shift = 1L << (level/2);
                target = second ? shift-target : target-shift;
                second = true;
            }
        }
        return index;
    }

    public static void main(String[] args) {
        long total = 0, a = 1, b = 1;
        for (int i = 2; i <= 45; ++i) {
            long next = a+b;
            a = b;
            b = next;
            total += locate(b, a);
        }
        System.out.println(total);
    }
}
