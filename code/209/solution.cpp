#include <iostream>
#include <vector>
using namespace std;

int main() {
    vector<bool> seen(64);
    long long answer = 1LL;
    for (int start = 0; start < 64; start++) {
        if (seen[start]) {
            continue;
        }
        int state = start;
        int length = 0;
        while (!seen[state]) {
            seen[state] = true;
            int bit = ((state >> 5) ^ ((state >> 4) & (state >> 3))) & 1;
            state = ((state << 1) & 63) | bit;
            length += 1;
        }
        // 长为 n 的环有 Lucas(n) 种不含相邻两个 1 的标记。
        long long previous = 2LL;
        long long current = 1LL;
        for (int i = 1; i < length; i++) {
            long long next = previous + current;
            previous = current;
            current = next;
        }
        answer *= current;
    }
    cout << answer << "\n";
}
