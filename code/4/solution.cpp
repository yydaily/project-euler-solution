#include <iostream>
using namespace std;

int main() {
    // 143 * 707 = 101101, so the largest palindrome has six digits.
    for (int half = 999; half >= 100; --half) {
        int palindrome = half;
        for (int n = half; n > 0; n /= 10)
            palindrome = palindrome * 10 + n % 10;

        // Every even-length palindrome is divisible by 11.
        // One factor must be a multiple of 11, and the other is at most 999.
        for (int factor = 990; factor * 999 >= palindrome; factor -= 11) {
            if (palindrome % factor == 0) {
                cout << palindrome << '\n';
                return 0;
            }
        }
    }
    return 0;
}
