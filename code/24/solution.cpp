#include <iostream>
#include <string>
#include <vector>
using namespace std;

int main() {
    string digits = "0123456789";
    size_t offset = 1'000'000 - 1;

    vector<size_t> factorial(digits.size(), 1);
    for (size_t i = 1; i < digits.size(); ++i)
        factorial[i] = factorial[i - 1] * i;

    // With n digits left, each choice of the next digit starts a block of (n - 1)! permutations.
    while (!digits.empty()) {
        size_t blockSize = factorial[digits.size() - 1];
        size_t index     = offset / blockSize;
        offset %= blockSize;
        cout << digits[index];
        digits.erase(index, 1);
    }
    cout << '\n';
    return 0;
}
