#include <iostream>

long long solve() {
    long long a = 0, b = 3, answer = 0;
    while (b <= 1000000000000000000LL) {
        answer ^= b;
        long long next = a ^ (b << 1);
        a = b;
        b = next;
    }
    return answer;
}

int main() {
    std::cout << solve() << '\n';
}
