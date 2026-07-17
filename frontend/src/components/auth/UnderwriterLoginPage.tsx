import { FormEvent, useMemo, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import {
  Alert,
  Box,
  Button,
  CircularProgress,
  Container,
  Paper,
  Stack,
  TextField,
  Typography,
} from '@mui/material';
import LoginOutlinedIcon from '@mui/icons-material/LoginOutlined';
import ShieldOutlinedIcon from '@mui/icons-material/ShieldOutlined';
import { useMutation } from '@tanstack/react-query';
import { ZodError } from 'zod';
import { authService } from '../../services/authService';
import { loginSchema, otpSchema } from '../../types/auth.types';
import { useAuth } from '../../hooks/useAuth';

type Step = 'credentials' | 'otp';

export function UnderwriterLoginPage() {
  const navigate = useNavigate();
  const { completeLogin } = useAuth();
  const [step, setStep] = useState<Step>('credentials');
  const [email, setEmail] = useState('underwriter@test.com');
  const [password, setPassword] = useState('underwriter123');
  const [otp, setOtp] = useState('');
  const [fieldError, setFieldError] = useState<string | null>(null);

  const loginMutation = useMutation({
    mutationFn: () => authService.login(email, password),
    onSuccess: () => {
      setFieldError(null);
      setStep('otp');
    },
  });

  const otpMutation = useMutation({
    mutationFn: () => authService.verifyOTP(email, otp),
    onSuccess: (tokens) => {
      completeLogin(tokens);
      navigate('/underwriter/dashboard', { replace: true });
    },
  });

  const serverError = useMemo(() => {
    const error = loginMutation.error ?? otpMutation.error;
    if (!error) {
      return null;
    }
    return 'Request failed. Check the backend service and entered values.';
  }, [loginMutation.error, otpMutation.error]);

  function handleLoginSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    try {
      loginSchema.parse({ email, password });
      setFieldError(null);
      loginMutation.mutate();
    } catch (error) {
      setFieldError(error instanceof ZodError ? error.errors[0]?.message ?? 'Invalid form' : 'Invalid form');
    }
  }

  function handleOTPSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    try {
      otpSchema.parse({ otp });
      setFieldError(null);
      otpMutation.mutate();
    } catch (error) {
      setFieldError(error instanceof ZodError ? error.errors[0]?.message ?? 'Invalid OTP' : 'Invalid OTP');
    }
  }

  const isLoading = loginMutation.isPending || otpMutation.isPending;

  return (
    <Box className="auth-page">
      <Container maxWidth="sm">
        <Paper elevation={0} className="auth-panel">
          <Stack spacing={3}>
            <Box>
              <Typography variant="h4" component="h1">
                AgroNexus
              </Typography>
              <Typography color="text.secondary" sx={{ mt: 1 }}>
                Underwriter Portal - Policy Management
              </Typography>
            </Box>

            {(fieldError || serverError) && <Alert severity="error">{fieldError ?? serverError}</Alert>}

            {step === 'credentials' ? (
              <Box component="form" onSubmit={handleLoginSubmit}>
                <Stack spacing={2.5}>
                  <TextField
                    autoComplete="email"
                    label="Email"
                    value={email}
                    onChange={(event) => setEmail(event.target.value)}
                    fullWidth
                  />
                  <TextField
                    autoComplete="current-password"
                    label="Password"
                    type="password"
                    value={password}
                    onChange={(event) => setPassword(event.target.value)}
                    fullWidth
                  />
                  <Button
                    disabled={isLoading}
                    endIcon={isLoading ? <CircularProgress color="inherit" size={18} /> : <LoginOutlinedIcon />}
                    size="large"
                    type="submit"
                    variant="contained"
                  >
                    Continue
                  </Button>
                </Stack>
              </Box>
            ) : (
              <Box component="form" onSubmit={handleOTPSubmit}>
                <Stack spacing={2.5}>
                  <Alert severity="info">Use the OTP printed by the auth service console.</Alert>
                  <TextField
                    autoComplete="one-time-code"
                    inputProps={{ inputMode: 'numeric', maxLength: 6 }}
                    label="OTP"
                    value={otp}
                    onChange={(event) => setOtp(event.target.value.replace(/\D/g, '').slice(0, 6))}
                    fullWidth
                  />
                  <Stack direction="row" spacing={1.5}>
                    <Button disabled={isLoading} onClick={() => setStep('credentials')} variant="outlined">
                      Back
                    </Button>
                    <Button
                      disabled={isLoading}
                      endIcon={isLoading ? <CircularProgress color="inherit" size={18} /> : <ShieldOutlinedIcon />}
                      size="large"
                      type="submit"
                      variant="contained"
                    >
                      Verify
                    </Button>
                  </Stack>
                </Stack>
              </Box>
            )}
          </Stack>
        </Paper>
      </Container>
    </Box>
  );
}