import java.util.*;

class Solver {
    public static void main(String[] args) {
        long rank = 1000000000000000000L + 1; // Include zero.
        int length = 19;
        List<String> words = new ArrayList<>();
        List<String> states = new ArrayList<>();
        states.add("");
        for (long p = 11; ; p *= 11) {
            String s = Long.toString(p);
            words.add(s);
            for (int i = 1; i < s.length(); i++) {
                String prefix = s.substring(0, i);
                if (!states.contains(prefix)) states.add(prefix);
            }
            if (p > Long.MAX_VALUE / 11) break;
        }

        int size = states.size();
        int[][] next = new int[size][10];
        for (int i = 0; i < size; i++) {
            for (int d = 0; d < 10; d++) {
                String s = states.get(i) + d;
                int best = 0;
                for (int k = 1; k < size; k++)
                    if (states.get(k).length() > states.get(best).length() &&
                        s.endsWith(states.get(k))) best = k;
                for (String word : words)
                    if (s.endsWith(word)) best = -1;
                next[i][d] = best;
            }
        }

        long[][] ways = new long[length + 1][size];
        for (int i = 0; i < size; i++) ways[0][i] = 1;
        for (int len = 1; len <= length; len++) {
            for (int i = 0; i < size; i++) {
                for (int dest : next[i])
                    if (dest >= 0) ways[len][i] = Math.min(rank, ways[len][i] + ways[len-1][dest]);
            }
        }

        int state = 0;
        long answer = 0;
        for (int left = length - 1; left >= 0; left--) {
            for (int d = 0; d < 10; d++) {
                int dest = next[state][d];
                if (dest < 0) continue;
                if (rank > ways[left][dest]) rank -= ways[left][dest];
                else {
                    answer = answer * 10 + d;
                    state = dest;
                    break;
                }
            }
        }
        System.out.println(answer);
    }
}
